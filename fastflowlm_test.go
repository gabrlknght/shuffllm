package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A server that speaks Ollama's API. FastFlowLM lists its whole catalogue
// with no sizes and says so in /v1/models; real Ollama lists what it has.
func ollamaLike(owner string, withSizes bool) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			size := ""
			if withSizes {
				size = `"size": 815000000, "digest": "abc",`
			}
			w.Write([]byte(`{"models":[{"name":"gemma3:1b",` + size + `"details":{"parameter_size":"1B","quantization_level":"Q4_1","family":"gemma3"}}]}`))
		case "/v1/models":
			w.Write([]byte(`{"object":"list","data":[{"id":"gemma3:1b","object":"model","owned_by":"` + owner + `"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestFastFlowLMCatalogue(t *testing.T) {
	flm := ollamaLike("FastFlowLM", false)
	defer flm.Close()
	src := ollamaSource{endpoint{provider: "Ollama @ 192.168.50.137", base: flm.URL, keyPrefix: "remote:x:8000:"}}
	got, err := src.List(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("list: %v %v", got, err)
	}
	if got[0].Provider != "FastFlowLM @ 192.168.50.137" {
		t.Errorf("provider = %q, want it to name FastFlowLM", got[0].Provider)
	}
	if !strings.Contains(got[0].Notes, "may not be downloaded") {
		t.Errorf("notes should warn that a listed model may not be downloaded: %q", got[0].Notes)
	}
	if p := probeServer(context.Background(), flm.URL, "", ""); !p.OK || p.Kind != "ollama" || p.KindName != "FastFlowLM" {
		t.Errorf("probe: %+v", p)
	}

	real := ollamaLike("library", true)
	defer real.Close()
	src = ollamaSource{endpoint{provider: "Ollama", base: real.URL, keyPrefix: "ollama:"}}
	got, _ = src.List(context.Background())
	if len(got) != 1 || got[0].Provider != "Ollama" || strings.Contains(got[0].Notes, "downloaded") {
		t.Errorf("real Ollama must stay as it was: %+v", got)
	}
	if p := probeServer(context.Background(), real.URL, "", ""); p.KindName != "Ollama" {
		t.Errorf("probe of real Ollama: %+v", p)
	}
}
