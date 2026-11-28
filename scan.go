package main

// Network scan (opt-in, from the Sources panel): look for model servers on
// this machine's local network. Model servers don't announce themselves
// (no mDNS), so we try their usual ports on each host of the local /24 and
// then confirm what answers with the same probe the Sources panel uses.
//
// Only private (RFC 1918) IPv4 networks are ever scanned, at most /22 each.
//   SCAN_SUBNETS  override, comma-separated CIDRs (required inside Docker,
//                 which only sees its own bridge network)
//   SCAN_PORTS    override the port list, comma-separated

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Default ports: Ollama, LM Studio, llama.cpp, vLLM/others, KoboldCpp, Jan.
var defaultScanPorts = []int{11434, 1234, 8080, 8000, 5001, 1337}

var scanMu sync.Mutex

type scanHit struct {
	URL         string `json:"url"`
	Host        string `json:"host"`
	Hostname    string `json:"hostname,omitempty"`
	Port        int    `json:"port"`
	Kind        string `json:"kind,omitempty"`
	KindName    string `json:"kind_name,omitempty"`
	Models      int    `json:"models"`
	NeedsKey    bool   `json:"needs_key"`
	ThisMachine bool   `json:"this_machine"`
	Saved       bool   `json:"saved"`   // already in your servers
	Builtin     bool   `json:"builtin"` // already checked automatically
}

type scanResult struct {
	Subnets []string  `json:"subnets"`
	Hosts   int       `json:"hosts"`
	Ports   []int     `json:"ports"`
	Found   []scanHit `json:"found"`
	TookMS  int64     `json:"took_ms"`
}

func scanPorts() []int {
	v := strings.TrimSpace(os.Getenv("SCAN_PORTS"))
	if v == "" {
		return defaultScanPorts
	}
	var ports []int
	for _, p := range strings.Split(v, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && n > 0 && n < 65536 {
			ports = append(ports, n)
		}
	}
	if len(ports) == 0 {
		return defaultScanPorts
	}
	return ports
}

// Interfaces that are containers, VMs or VPNs — not "your network".
var skipIfacePrefixes = []string{"docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "podman", "cni", "flannel", "lxc", "lxd", "tun", "tap", "wg", "tailscale", "zt", "utun"}

func scanSubnets() ([]*net.IPNet, error) {
	if v := strings.TrimSpace(os.Getenv("SCAN_SUBNETS")); v != "" {
		var out []*net.IPNet
		for _, c := range strings.Split(v, ",") {
			_, n, err := net.ParseCIDR(strings.TrimSpace(c))
			if err != nil {
				return nil, fmt.Errorf("SCAN_SUBNETS: %q isn't a CIDR like 192.168.1.0/24", c)
			}
			ones, _ := n.Mask.Size()
			if n.IP.To4() == nil || !n.IP.IsPrivate() || ones < 22 {
				return nil, fmt.Errorf("SCAN_SUBNETS: %s must be a private IPv4 network, /22 or smaller", n)
			}
			out = append(out, n)
		}
		return out, nil
	}
	if inDocker() {
		return nil, fmt.Errorf("inside Docker the app can't see your network. Set SCAN_SUBNETS (e.g. 192.168.1.0/24), or add servers by address")
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []*net.IPNet
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		skip := false
		for _, p := range skipIfacePrefixes {
			if strings.HasPrefix(strings.ToLower(ifc.Name), p) {
				skip = true
			}
		}
		if skip {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil || !ipn.IP.IsPrivate() {
				continue
			}
			// Your own /24 at most, even on a bigger network.
			ones, _ := ipn.Mask.Size()
			if ones < 24 {
				ones = 24
			}
			mask := net.CIDRMask(ones, 32)
			n := &net.IPNet{IP: ipn.IP.Mask(mask), Mask: mask}
			if !seen[n.String()] {
				seen[n.String()] = true
				out = append(out, n)
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no private network found to scan. Add servers by address instead")
	}
	return out, nil
}

// hostsIn lists usable host addresses (no network/broadcast address).
func hostsIn(n *net.IPNet) []net.IP {
	var out []net.IP
	base := n.IP.To4()
	ones, _ := n.Mask.Size()
	size := 1 << (32 - ones)
	start := uint32(base[0])<<24 | uint32(base[1])<<16 | uint32(base[2])<<8 | uint32(base[3])
	for i := 1; i < size-1; i++ {
		v := start + uint32(i)
		out = append(out, net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v)))
	}
	return out
}

func runScan(ctx context.Context, db *sql.DB) (scanResult, error) {
	started := time.Now()
	subnets, err := scanSubnets()
	if err != nil {
		return scanResult{}, err
	}
	ports := scanPorts()
	res := scanResult{Ports: ports, Found: []scanHit{}}
	var hosts []net.IP
	for _, n := range subnets {
		res.Subnets = append(res.Subnets, n.String())
		hosts = append(hosts, hostsIn(n)...)
	}
	res.Hosts = len(hosts)

	// 1. Which host:port pairs accept a TCP connection?
	type target struct {
		ip   string
		port int
	}
	jobs := make(chan target)
	var mu sync.Mutex
	var open []target
	var wg sync.WaitGroup
	dialer := guardedDialer(400 * time.Millisecond)
	for w := 0; w < 200; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				if ctx.Err() != nil {
					continue
				}
				c, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(t.ip, strconv.Itoa(t.port)))
				if err == nil {
					c.Close()
					mu.Lock()
					open = append(open, t)
					mu.Unlock()
				}
			}
		}()
	}
	for _, h := range hosts {
		for _, p := range ports {
			jobs <- target{h.String(), p}
		}
	}
	close(jobs)
	wg.Wait()

	// 2. Is it a model server? (Same probe as the Sources panel's Test.)
	savedHosts := map[string]bool{}
	for _, s := range loadSources(db, false) {
		if u, err := url.Parse(s.URL); err == nil {
			savedHosts[u.Host] = true
		}
	}
	var pwg sync.WaitGroup
	for _, t := range open {
		pwg.Add(1)
		go func(t target) {
			defer pwg.Done()
			hostport := net.JoinHostPort(t.ip, strconv.Itoa(t.port))
			base := "http://" + hostport
			pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			p := probeServer(pctx, base, "", "auto")
			if !p.OK && !p.NeedsKey {
				return // something else listening on that port
			}
			// Lots of web apps answer 401 to everything; only call it a
			// locked model server if the refusal is a JSON API error.
			if p.NeedsKey && !authErrorLooksLikeAPI(pctx, base) {
				return
			}
			hit := scanHit{URL: base, Host: t.ip, Port: t.port, Kind: p.Kind, KindName: p.KindName,
				Models: p.Models, NeedsKey: p.NeedsKey, ThisMachine: isLocalHost(t.ip), Saved: savedHosts[hostport]}
			// Built-in sources already cover Ollama/LM Studio on this machine.
			hit.Builtin = hit.ThisMachine && ((t.port == 11434 && sourceURL("OLLAMA_URL", 11434) != "") ||
				(t.port == 1234 && sourceURL("LMSTUDIO_URL", 1234) != ""))
			lctx, lcancel := context.WithTimeout(ctx, 600*time.Millisecond)
			if names, err := net.DefaultResolver.LookupAddr(lctx, t.ip); err == nil && len(names) > 0 {
				hit.Hostname = strings.TrimSuffix(names[0], ".")
			}
			lcancel()
			mu.Lock()
			res.Found = append(res.Found, hit)
			mu.Unlock()
		}(t)
	}
	pwg.Wait()
	res.Found = mergeSameMachine(res.Found)
	sort.Slice(res.Found, func(i, j int) bool {
		a, b := net.ParseIP(res.Found[i].Host).To4(), net.ParseIP(res.Found[j].Host).To4()
		if c := strings.Compare(string(a), string(b)); c != 0 {
			return c < 0
		}
		return res.Found[i].Port < res.Found[j].Port
	})
	res.TookMS = time.Since(started).Milliseconds()
	return res, ctx.Err()
}

// authErrorLooksLikeAPI: llama-server & co. refuse with a JSON error body
// ({"error": …}); a login-protected website refuses with HTML.
func authErrorLooksLikeAPI(ctx context.Context, base string) bool {
	req, err := http.NewRequestWithContext(ctx, "GET", modelsURL(base), nil)
	if err != nil {
		return false
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 401 && resp.StatusCode != 403 {
		return false
	}
	var body map[string]interface{}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body) != nil {
		return false
	}
	_, ok := body["error"]
	return ok
}

// mergeSameMachine collapses one machine reached via several addresses
// (e.g. wired + Wi-Fi) into a single entry per port, preferring a saved one.
func mergeSameMachine(hits []scanHit) []scanHit {
	best := map[string]int{}
	var out []scanHit
	for _, h := range hits {
		id := h.Host
		if h.Hostname != "" {
			id = strings.ToLower(h.Hostname)
		} else if h.ThisMachine {
			id = "this-machine"
		}
		k := id + "|" + strconv.Itoa(h.Port)
		if i, ok := best[k]; ok {
			if h.Saved && !out[i].Saved {
				out[i] = h
			}
			continue
		}
		best[k] = len(out)
		out = append(out, h)
	}
	return out
}

func handleScan(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	if !scanMu.TryLock() {
		writeJSON(w, 409, map[string]string{"error": "a scan is already running"})
		return
	}
	defer scanMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := runScan(ctx, db)
	if err != nil {
		audit(r, "network-scan", map[string]any{"error": err.Error()})
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	audit(r, "network-scan", map[string]any{"subnets": res.Subnets, "hosts": res.Hosts, "found": len(res.Found)})
	writeJSON(w, 200, res)
}
