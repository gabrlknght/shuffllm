package main

// Where the app may connect. ShuffLLM reads model lists from servers on your
// own computer and network, nothing else: every connection it opens goes
// through guardedDial, which checks the address after DNS has resolved it
// (so a name can't be pointed somewhere else later). Allowed: loopback,
// private networks (10/8, 172.16/12, 192.168/16, fc00::/7), link-local and
// 100.64/10 (Tailscale and other overlay networks). Never: cloud metadata
// addresses. ALLOW_PUBLIC_SOURCES=1 also allows public addresses, for a
// model server you reach over the internet.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"syscall"
	"time"
)

var errPublicAddress = errors.New("ShuffLLM only connects to model servers on your own computer and network; set ALLOW_PUBLIC_SOURCES=1 to allow other addresses")

var cgnat = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// metadataIPs answer with a cloud machine's credentials: never, whatever the settings.
var metadataIPs = []net.IP{net.ParseIP("169.254.169.254"), net.ParseIP("fd00:ec2::254"), net.ParseIP("100.100.100.200")}

func allowedTarget(ip net.IP) error {
	for _, m := range metadataIPs {
		if ip.Equal(m) {
			return fmt.Errorf("%s is a cloud metadata address: ShuffLLM never connects to it", ip)
		}
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || cgnat.Contains(ip) {
		return nil
	}
	if os.Getenv("ALLOW_PUBLIC_SOURCES") == "1" {
		return nil
	}
	return errPublicAddress
}

func guardControl(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("unexpected address %q", address)
	}
	return allowedTarget(ip)
}

// guardedDialer is a net.Dialer that refuses addresses outside your network.
func guardedDialer(timeout time.Duration) *net.Dialer {
	return &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second, Control: guardControl}
}

func guardedTransport() *http.Transport {
	d := guardedDialer(10 * time.Second)
	return &http.Transport{
		Proxy:                 nil, // straight to the server: a proxy would hide where the connection really goes
		DialContext:           func(ctx context.Context, n, a string) (net.Conn, error) { return d.DialContext(ctx, n, a) },
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}
