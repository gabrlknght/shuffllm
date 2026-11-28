package main

// HTTP model sources: Ollama, LM Studio, and any OpenAI-compatible server
// (vLLM, LocalAI, Jan, KoboldCpp, llama-server, text-generation-webui…).
//
// Sources come from three places:
//   - built-in defaults: Ollama and LM Studio on this machine
//   - environment:  OLLAMA_URL / LMSTUDIO_URL (URL or "off"),
//                   OPENAI_ENDPOINTS = comma-separated label|url[|apikey]
//   - the Sources panel in the app (saved in the database; see sources.go)
// Defaults use localhost natively, host.docker.internal inside Docker.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// endpoint is what every HTTP source needs to know about its server.
type endpoint struct {
	id        string // source id in import reports
	label     string // shown in reports
	provider  string // shown on cards
	base      string // server URL, no trailing slash
	apiKey    string
	keyPrefix string // prefix for card seed keys, must stay stable
	// remoteHost is set when the server runs on another machine: its model
	// file paths are then qualified with the host (the same path on two
	// machines is two different files) and never read from local disk.
	remoteHost string
}

func (e endpoint) ID() string    { return e.id }
func (e endpoint) Label() string { return e.label }

func configuredSources(db dbQuerier) []Source {
	srcs := []Source{iniSource{}}
	if u := sourceURL("OLLAMA_URL", 11434); u != "" {
		srcs = append(srcs, ollamaSource{endpoint{id: "ollama", label: "Ollama", provider: "Ollama",
			base: u, keyPrefix: "ollama:", remoteHost: remoteHostOf(u)}})
	}
	if u := sourceURL("LMSTUDIO_URL", 1234); u != "" {
		srcs = append(srcs, lmstudioSource{endpoint{id: "lmstudio", label: "LM Studio", provider: "LM Studio",
			base: u, keyPrefix: "lmstudio:", remoteHost: remoteHostOf(u)}})
	}
	for _, spec := range strings.Split(os.Getenv("OPENAI_ENDPOINTS"), ",") {
		parts := strings.Split(strings.TrimSpace(spec), "|")
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		label := strings.TrimSpace(parts[0])
		base := strings.TrimRight(strings.TrimSpace(parts[1]), "/")
		e := endpoint{id: "openai:" + label, label: label, provider: label, base: base,
			keyPrefix: "openai:" + label + ":", remoteHost: remoteHostOf(base)}
		if len(parts) > 2 {
			e.apiKey = strings.TrimSpace(parts[2])
		}
		srcs = append(srcs, openaiSource{e})
	}
	if db != nil {
		for _, s := range loadSources(db, true) {
			if s.Enabled {
				srcs = append(srcs, s.toSource())
			}
		}
	}
	return append(srcs, ggufSource{}) // last: only adds files no other source covered
}

func defaultHost() string {
	if inDocker() {
		return "host.docker.internal"
	}
	return "localhost"
}

// A var so tests can pretend to be inside Docker.
var inDocker = func() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

func sourceURL(env string, port int) string {
	v := strings.TrimSpace(os.Getenv(env))
	switch strings.ToLower(v) {
	case "off", "none", "false", "0":
		return ""
	case "":
		return fmt.Sprintf("http://%s:%d", defaultHost(), port)
	}
	return strings.TrimRight(v, "/")
}

// ── Local vs remote ──

var (
	localIPsOnce sync.Once
	localIPs     map[string]bool
)

func isLocalHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	if h == "localhost" || h == "host.docker.internal" || h == "" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	localIPsOnce.Do(func() {
		localIPs = map[string]bool{}
		if addrs, err := net.InterfaceAddrs(); err == nil {
			for _, a := range addrs {
				if ipn, ok := a.(*net.IPNet); ok {
					localIPs[ipn.IP.String()] = true
				}
			}
		}
		if name, err := os.Hostname(); err == nil {
			localIPs[strings.ToLower(name)] = true
		}
	})
	return localIPs[h]
}

// remoteHostOf returns "host:port" for a server on another machine, or ""
// if it runs here.
func remoteHostOf(base string) string {
	u, err := url.Parse(base)
	if err != nil || isLocalHost(u.Hostname()) {
		return ""
	}
	return u.Host
}

// qualifyPath turns a model path reported by a server into the path we use
// for de-duplication, plus its size when the file is readable here.
func (e endpoint) qualifyPath(modelPath string) (path string, sizeGB float64) {
	if modelPath == "" {
		return "", 0
	}
	if e.remoteHost != "" {
		return e.remoteHost + ":" + modelPath, 0
	}
	return resolvePath(modelPath), ggufSizeGB(modelPath)
}

// ── HTTP helpers ──

var httpClient = &http.Client{Transport: guardedTransport()} // only your computer and network (netguard.go)

type httpStatusError struct {
	code int
	url  string
}

func (e httpStatusError) Error() string {
	if e.code == 401 || e.code == 403 {
		return "needs an API key (HTTP " + fmt.Sprint(e.code) + ")"
	}
	return fmt.Sprintf("HTTP %d from %s", e.code, e.url)
}

func getJSON(ctx context.Context, url, apiKey string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return friendlyNetErr(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return httpStatusError{resp.StatusCode, url}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func friendlyNetErr(err error) error {
	msg := err.Error()
	switch {
	case errors.Is(err, errPublicAddress):
		return errPublicAddress
	case strings.Contains(msg, "connection refused"):
		return fmt.Errorf("not running (connection refused)")
	case strings.Contains(msg, "no such host"):
		return fmt.Errorf("host not found")
	case strings.Contains(msg, "no route to host") || strings.Contains(msg, "host is unreachable"):
		return fmt.Errorf("host unreachable")
	case strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "Timeout"):
		return fmt.Errorf("timed out")
	}
	return err
}

func isEmbedding(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "embed") || strings.Contains(n, "rerank")
}

// ── Ollama ──

type ollamaSource struct{ endpoint }

func (s ollamaSource) List(ctx context.Context) ([]Candidate, error) {
	var resp struct {
		Models []struct {
			Name    string `json:"name"`
			Size    int64  `json:"size"`
			Details struct {
				Family            string `json:"family"`
				ParameterSize     string `json:"parameter_size"`
				QuantizationLevel string `json:"quantization_level"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := getJSON(ctx, s.base+"/api/tags", s.apiKey, &resp); err != nil {
		return nil, err
	}
	// FastFlowLM speaks Ollama's API, but its list is its whole catalogue:
	// models it can download as well as the ones it has, with no sizes.
	provider, note := s.provider, ""
	if isFastFlowLM(ctx, s.base, s.apiKey) {
		provider = "FastFlowLM" + strings.TrimPrefix(provider, "Ollama")
		note = "listed by FastFlowLM, may not be downloaded"
	}
	var out []Candidate
	for _, m := range resp.Models {
		if isEmbedding(m.Name) || m.Details.Family == "nomic-bert" || m.Details.Family == "bert" {
			continue
		}
		name := strings.TrimSuffix(m.Name, ":latest")
		out = append(out, Candidate{
			Key: s.keyPrefix + m.Name, Name: name, Provider: provider,
			Quant: m.Details.QuantizationLevel, SizeGB: bytesToGB(m.Size),
			Notes: joinNotes(m.Details.ParameterSize, m.Details.Family, note),
		})
	}
	return out, nil
}

// isFastFlowLM: the server's OpenAI-style model list says who owns its models.
func isFastFlowLM(ctx context.Context, base, apiKey string) bool {
	var r openaiModels
	if err := getJSON(ctx, base+"/v1/models", apiKey, &r); err != nil || len(r.Data) == 0 {
		return false
	}
	return strings.EqualFold(r.Data[0].OwnedBy, "FastFlowLM")
}

// ── LM Studio ──

type lmstudioSource struct{ endpoint }

func (s lmstudioSource) List(ctx context.Context) ([]Candidate, error) {
	// /api/v0 has quant/arch/context; fall back to plain /v1/models on older builds.
	var resp struct {
		Data []struct {
			ID               string `json:"id"`
			Type             string `json:"type"`
			Arch             string `json:"arch"`
			Quantization     string `json:"quantization"`
			CompatType       string `json:"compatibility_type"`
			MaxContextLength int    `json:"max_context_length"`
		} `json:"data"`
	}
	if err := getJSON(ctx, s.base+"/api/v0/models", s.apiKey, &resp); err != nil {
		if err2 := getJSON(ctx, s.base+"/v1/models", s.apiKey, &resp); err2 != nil {
			return nil, err
		}
	}
	var out []Candidate
	for _, m := range resp.Data {
		if m.Type == "embeddings" || isEmbedding(m.ID) {
			continue
		}
		var ctxNote, vision string
		if m.MaxContextLength > 0 {
			ctxNote = ctxLabel(m.MaxContextLength)
		}
		if m.Type == "vlm" {
			vision = "vision"
		}
		quant := m.Quantization
		if quant == "" {
			quant = detectQuant(m.ID)
		}
		out = append(out, Candidate{
			Key: s.keyPrefix + m.ID, Name: m.ID, Provider: s.provider, Quant: quant,
			Notes: joinNotes(ctxNote, m.Arch, vision, m.CompatType),
		})
	}
	return out, nil
}

// ── Generic OpenAI-compatible (/v1/models), incl. llama-server router ──

type openaiSource struct{ endpoint }

type openaiModels struct {
	Data []struct {
		ID      string   `json:"id"`
		OwnedBy string   `json:"owned_by"`
		Aliases []string `json:"aliases"` // llama-server router
		Context int      `json:"context_length"`
		Status  struct {
			Args []string `json:"args"`
		} `json:"status"`
		Architecture struct {
			Input []string `json:"input_modalities"`
		} `json:"architecture"`
	} `json:"data"`
}

func modelsURL(base string) string {
	if strings.HasSuffix(base, "/v1") {
		return base + "/models"
	}
	return base + "/v1/models"
}

func (s openaiSource) List(ctx context.Context) ([]Candidate, error) {
	var resp openaiModels
	if err := getJSON(ctx, modelsURL(s.base), s.apiKey, &resp); err != nil {
		return nil, err
	}
	var out []Candidate
	for _, m := range resp.Data {
		if isEmbedding(m.ID) {
			continue
		}
		c := Candidate{
			Key: s.keyPrefix + m.ID, Name: m.ID, AltNames: m.Aliases,
			Provider: s.provider, Quant: detectQuant(m.ID),
		}
		// llama-server router mode exposes launch args: model path, ctx size.
		var modelPath, hfRepo string
		ctx := 0
		for i := 0; i+1 < len(m.Status.Args); i++ {
			switch m.Status.Args[i] {
			case "--model", "-m":
				modelPath = m.Status.Args[i+1]
			case "--hf-repo", "-hf", "-hfr":
				hfRepo = m.Status.Args[i+1]
			case "--ctx-size", "-c":
				fmt.Sscanf(m.Status.Args[i+1], "%d", &ctx)
			}
		}
		// Loaded by Hugging Face repo name: find it in the local HF cache when
		// the server is on this machine; remotely the repo spec is its identity.
		if modelPath == "" && hfRepo != "" {
			if _, tag, ok := strings.Cut(hfRepo, ":"); ok {
				c.Quant = strings.ToUpper(tag)
			}
			if s.remoteHost != "" {
				c.Path = s.remoteHost + ":hf:" + hfRepo
			} else {
				modelPath = hfCachedModel(hfRepo)
			}
		}
		if modelPath != "" {
			if q := detectQuant(filepath.Base(modelPath)); q != "" {
				c.Quant = q
			} else if q := detectQuant(filepath.Base(filepath.Dir(modelPath))); q != "" {
				c.Quant = q
			}
			c.Path, c.SizeGB = s.qualifyPath(modelPath)
		}
		if ctx == 0 {
			ctx = m.Context
		}
		var ctxNote, vision string
		if ctx > 0 {
			ctxNote = ctxLabel(ctx)
		}
		for _, in := range m.Architecture.Input {
			if in == "image" {
				vision = "vision"
			}
		}
		c.Notes = joinNotes(ctxNote, vision)
		out = append(out, c)
	}
	return out, nil
}
