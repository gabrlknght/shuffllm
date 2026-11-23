package main

import "testing"

func TestFixIPLabels(t *testing.T) {
	db := testDB(t)
	migrateSources(db)
	db.Exec(`INSERT INTO sources(label, kind, url) VALUES('192','ollama','http://192.168.50.50:11434'), ('rig','ollama','http://10.0.0.9:11434')`)
	add := func(name, provider, key string) {
		if _, err := db.Exec(`INSERT INTO models(name,provider,rating,seed_key) VALUES(?,?,0,?)`, name, provider, key); err != nil {
			t.Fatal(err)
		}
	}
	add("a", "Ollama @ 192", "remote:192.168.50.50:11434:a")
	add("b", "FastFlowLM @ 192", "remote:192.168.50.50:11434:b")
	add("c", "Ollama @ 192", "remote:192.168.9.9:11434:c") // another server: leave it
	add("d", "Ollama @ rig", "remote:10.0.0.9:11434:d")
	fixIPLabels(db)
	want := map[string]string{"a": "Ollama @ 192.168.50.50", "b": "FastFlowLM @ 192.168.50.50", "c": "Ollama @ 192", "d": "Ollama @ rig"}
	check := func() {
		for n, w := range want {
			var got string
			db.QueryRow(`SELECT provider FROM models WHERE name=?`, n).Scan(&got)
			if got != w {
				t.Errorf("%s: provider %q, want %q", n, got, w)
			}
		}
	}
	check()
	var label string
	db.QueryRow(`SELECT label FROM sources WHERE url='http://192.168.50.50:11434'`).Scan(&label)
	if label != "192.168.50.50" {
		t.Errorf("label %q", label)
	}
	// Renaming a server renames its cards
	relabelSourceCards(db, "http://192.168.50.50:11434", "192.168.50.50", "Homelab")
	want["a"], want["b"] = "Ollama @ Homelab", "FastFlowLM @ Homelab"
	check()
}
