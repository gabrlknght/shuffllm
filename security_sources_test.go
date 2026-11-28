package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// keySpy is a model server that records the API keys sent to it.
func keySpy(t *testing.T) (*httptest.Server, func() []string) {
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), seen...) }
}

// A saved server's API key goes only to the address it was saved for.
// Someone who can edit the deck mustn't be able to "test" or re-point a
// saved server at their own address and collect the key.
func TestStoredKeyStaysWithItsAddress(t *testing.T) {
	db := testDB(t)
	migrateSources(db)
	home, homeSeen := keySpy(t)
	other, otherSeen := keySpy(t)
	res, err := db.Exec(`INSERT INTO sources(label, kind, url, api_key) VALUES('rig','openai',?, 'sk-secret')`, home.URL)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	h := handleSources(db)
	call := func(method, path string, body any) {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(b))
		h(httptest.NewRecorder(), r)
	}

	call("POST", "/api/sources/test", map[string]any{"id": id, "url": other.URL})
	call("PUT", "/api/sources/"+itoa(id), map[string]any{"url": other.URL, "label": "rig"})
	for _, a := range otherSeen() {
		if a != "" {
			t.Fatalf("the stored key went to another address: %q", a)
		}
	}

	// Its own address still gets it
	db.Exec(`UPDATE sources SET url=?, api_key='sk-secret' WHERE id=?`, home.URL, id)
	call("POST", "/api/sources/test", map[string]any{"id": id, "url": home.URL})
	got := homeSeen()
	if len(got) == 0 || got[len(got)-1] != "Bearer sk-secret" {
		t.Fatalf("own address didn't get the key: %q", got)
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }
