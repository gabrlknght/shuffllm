package main

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestOnlyOwnNetworkByDefault(t *testing.T) {
	t.Setenv("ALLOW_PUBLIC_SOURCES", "")
	for _, ok := range []string{"127.0.0.1", "::1", "10.1.2.3", "172.16.5.5", "192.168.50.50", "fd12::1", "169.254.10.10", "100.101.102.103"} {
		if err := allowedTarget(net.ParseIP(ok)); err != nil {
			t.Errorf("%s refused: %v", ok, err)
		}
	}
	for _, no := range []string{"8.8.8.8", "1.1.1.1", "2606:4700::1111", "172.32.0.1", "192.169.0.1"} {
		if err := allowedTarget(net.ParseIP(no)); !errors.Is(err, errPublicAddress) {
			t.Errorf("%s allowed", no)
		}
	}
	t.Setenv("ALLOW_PUBLIC_SOURCES", "1")
	if err := allowedTarget(net.ParseIP("8.8.8.8")); err != nil {
		t.Errorf("ALLOW_PUBLIC_SOURCES=1 still refuses: %v", err)
	}
	for _, m := range []string{"169.254.169.254", "fd00:ec2::254", "100.100.100.200"} { // never, whatever the settings
		if allowedTarget(net.ParseIP(m)) == nil {
			t.Errorf("cloud metadata %s allowed", m)
		}
	}
}

// The check runs on the connection itself, after DNS: the app's HTTP client
// can't reach a public address even by name.
func TestHTTPClientRefusesPublicAddresses(t *testing.T) {
	t.Setenv("ALLOW_PUBLIC_SOURCES", "")
	var out any
	err := getJSON(context.Background(), "http://8.8.8.8:80/v1/models", "", &out)
	if !errors.Is(err, errPublicAddress) {
		t.Fatalf("got %v, want the own-network refusal", err)
	}
}
