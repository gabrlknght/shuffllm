package main

// The Go copy of the cleanup prompt's name check (static/prompt-safety.js,
// unsafeReason). The page decides with its own copy which cards get no
// command; this one flags such models when they're imported, so the log and
// audit.log say a server listed a name that could run something.
//
// Both copies are tested against the same cases
// (scripts/prompt-safety-cases.json), and FuzzUnsafeReason checks this one
// against a plain list of the characters it must never pass.
//
// Where the two could differ, this copy is the stricter: JavaScript's \s is
// matched by hand (Go's is ASCII only), and U+0085 counts as a space here.

import (
	"log"
	"strings"
	"unicode"
)

// Characters that make a model id unsafe in a command (besides spaces and
// control characters), and the smaller set for file paths, which may hold
// spaces, quotes and brackets that the prompt's commands quote.
const (
	unsafeIDChars   = "`$;|&<>\"'\\*?(){}[]!#~^%"
	unsafePathChars = "`$;|&<>\"*?!"
)

// jsSpace: what JavaScript's \s matches, plus U+0085.
func jsSpace(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' }

func isControl(r rune) bool { return r <= 0x1f || r == 0x7f }

func unsafeID(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return jsSpace(r) || isControl(r) || strings.ContainsRune(unsafeIDChars, r)
	})
}

func unsafePath(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return isControl(r) || strings.ContainsRune(unsafePathChars, r)
	})
}

// splitRemote: "host:port:id" as the page's splitHost reads it. The host is
// an IPv6 address in brackets (hex digits, ':' and '.'), or one or more
// characters other than ':', '/', '[', ']' and spaces; the port is digits.
func splitRemote(s string) (id string, ok bool) {
	var host, rest string
	if strings.HasPrefix(s, "[") {
		inner, after, found := strings.Cut(s[1:], "]")
		if !found || inner == "" || !strings.HasPrefix(after, ":") ||
			strings.ContainsFunc(inner, func(r rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF:.", r) }) {
			return "", false
		}
		host, rest = inner, after[1:]
	} else {
		var found bool
		host, rest, found = strings.Cut(s, ":")
		if !found || host == "" || strings.ContainsFunc(host, func(r rune) bool { return r == '/' || r == '[' || r == ']' || jsSpace(r) }) {
			return "", false
		}
	}
	port, id, found := strings.Cut(rest, ":")
	if !found || port == "" || strings.ContainsFunc(port, func(r rune) bool { return r < '0' || r > '9' }) {
		return "", false
	}
	return id, true
}

// unsafeReason: why a model can't be given a command: "name", "path" or ""
// (it can). Same rules as the page's unsafeReason.
func unsafeReason(seedKey, modelPath string) string {
	kind, rest := "", ""
	if i := strings.Index(seedKey, ":"); i >= 0 {
		kind, rest = seedKey[:i+1], seedKey[i+1:]
	}
	id := ""
	switch kind {
	case "remote:":
		id = rest
		if r, ok := splitRemote(rest); ok {
			id = r
		}
	case "ollama:", "lmstudio:":
		id = rest
	}
	if id != "" && unsafeID(id) {
		return "name"
	}
	if unsafePath(modelPath) || (kind == "gguf:" && unsafePath(rest)) {
		return "path"
	}
	return ""
}

// flagUnsafeImport notes a newly imported model whose name or path isn't
// safe in a command. The card is still added (it's the deck's job to show
// what a server lists); the cleanup prompt gives it no command.
func flagUnsafeImport(name, provider, seedKey, modelPath string) {
	why := unsafeReason(seedKey, modelPath)
	if why == "" {
		return
	}
	log.Printf("⚠  import: %q from %s has a %s that isn't safe in a command; cleanup instructions will give no command for it", name, provider, map[string]string{"name": "name", "path": "file path"}[why])
	audit(nil, "unsafe-"+why, map[string]any{"name": name, "provider": provider, "key": seedKey})
}
