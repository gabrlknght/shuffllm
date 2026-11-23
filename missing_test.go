package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

// A source with a fixed answer, or a failure (a server that's down).
type fakeSource struct {
	ollamaSource
	cands []Candidate
	err   error
}

func (f fakeSource) List(context.Context) ([]Candidate, error) { return f.cands, f.err }

func TestFindMissing(t *testing.T) {
	db := testDB(t)
	add := func(name, key, path string, approved any) int64 {
		res, err := db.Exec(`INSERT INTO models(name,provider,rating,approved,seed_key,model_path) VALUES(?,?,0,?,?,?)`, name, "Ollama", approved, key, path)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	gone := add("gemma3:270m", "ollama:gemma3:270m", "", false)
	add("qwen3:0.6b", "ollama:qwen3:0.6b", "", true)
	add("renamed by me", "ollama:smollm2:135m", "", nil)        // listed under its key's name
	add("Qwen Coder", "ollama:qwen2.5-coder:7b", "", nil)       // gone from Ollama, but llama.cpp serves it by name
	add("on the rig", "remote:rig:8080:big-model", "", nil)     // its server is down: unknown, not missing
	add("hand made", "", "", nil)                               // no source: never checked
	add("a file", "gguf:/models/a.gguf", "/models/a.gguf", nil) // the folder scan didn't run
	ollama := fakeSource{ollamaSource: ollamaSource{endpoint{keyPrefix: "ollama:"}}, cands: []Candidate{
		{Key: "ollama:qwen3:0.6b", Name: "qwen3:0.6b"},
		{Key: "ollama:smollm2:135m", Name: "smollm2:135m"},
	}}
	llama := fakeSource{ollamaSource: ollamaSource{endpoint{keyPrefix: "llamacpp:"}}, cands: []Candidate{
		{Key: "llamacpp:coder", Name: "qwen coder"},
	}}
	rig := fakeSource{ollamaSource: ollamaSource{endpoint{keyPrefix: "remote:rig:8080:"}}, err: fmt.Errorf("connection refused")}
	sources := []Source{ollama, llama, rig}
	results := listSources(sources)

	got := findMissing(db, sources, results)
	if len(got) != 1 || got[0].ID != gone || got[0].Approved == nil || *got[0].Approved || got[0].Source != "ollama" {
		b, _ := json.Marshal(got)
		t.Fatalf("want only gemma3:270m (rejected, from ollama), got %s", b)
	}

	// Nothing answered: nothing is missing
	if got := findMissing(db, []Source{rig}, listSources([]Source{rig})); len(got) != 0 {
		t.Fatalf("a source that's down must not mark cards missing, got %d", len(got))
	}
}

func TestDeleteGoneDoesNotHideFromImport(t *testing.T) {
	db := testDB(t)
	res, _ := db.Exec(`INSERT INTO models(name,provider,rating,seed_key) VALUES('a','Ollama',0,'ollama:a')`)
	a, _ := res.LastInsertId()
	res, _ = db.Exec(`INSERT INTO models(name,provider,rating,seed_key) VALUES('b','Ollama',0,'ollama:b')`)
	b, _ := res.LastInsertId()
	api(t, db, "DELETE", fmt.Sprintf("/api/models/%d?gone=1", a), "")
	api(t, db, "DELETE", fmt.Sprintf("/api/models/%d", b), "")
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM deleted_imports WHERE key='key:ollama:a'`).Scan(&n)
	if n != 0 {
		t.Error("a card removed because its model is gone should come back if the model is reinstalled")
	}
	db.QueryRow(`SELECT COUNT(*) FROM deleted_imports WHERE key='key:ollama:b'`).Scan(&n)
	if n != 1 {
		t.Error("an ordinary delete still keeps the card out of Import")
	}
}

func TestRestoreChosenDeletedImports(t *testing.T) {
	db := testDB(t)
	for _, k := range []string{"key:ollama:a", "path:/m/a.gguf", "key:ollama:b"} {
		db.Exec(`INSERT INTO deleted_imports(key, name) VALUES(?, 'x')`, k)
	}
	api(t, db, "POST", "/api/seed/restore", `{"keys":["key:ollama:a","path:/m/a.gguf","DROP TABLE models"]}`)
	var left []string
	rows, _ := db.Query(`SELECT key FROM deleted_imports ORDER BY key`)
	for rows.Next() {
		var k string
		rows.Scan(&k)
		left = append(left, k)
	}
	rows.Close()
	if len(left) != 1 || left[0] != "key:ollama:b" {
		t.Fatalf("only the chosen card's deletion should be forgotten, left %v", left)
	}
}

func TestRelabelFastFlowLM(t *testing.T) {
	db := testDB(t)
	db.Exec(`INSERT INTO models(name,provider,rating,seed_key) VALUES('a','Ollama @ rig',0,'remote:rig:8000:a')`)
	db.Exec(`INSERT INTO models(name,provider,rating,seed_key) VALUES('b','My NPU box',0,'remote:rig:8000:b')`)
	for _, n := range []string{"a", "b"} {
		relabelFastFlowLM(db, Candidate{Key: "remote:rig:8000:" + n, Name: n, Provider: "FastFlowLM @ rig"})
	}
	var a, b string
	db.QueryRow(`SELECT provider FROM models WHERE name='a'`).Scan(&a)
	db.QueryRow(`SELECT provider FROM models WHERE name='b'`).Scan(&b)
	if a != "FastFlowLM @ rig" || b != "My NPU box" {
		t.Fatalf("want the app's old label fixed and yours kept, got %q, %q", a, b)
	}
}
