package main

// GGUF folder scanner: finds *.gguf files in the usual places local tools
// download to, and reads each file's metadata header (never the weights).
//
// Configuration:
//   MODEL_DIRS  extra folders to scan, separated by ":" (";" on Windows)
//   GGUF_SCAN   "off" disables scanning entirely
//
// Files already linked to a card (by resolved path, via models.ini or
// llama-server) are skipped, so the scanner only adds models nothing else knew.

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type ggufSource struct{}

func (ggufSource) ID() string    { return "gguf" }
func (ggufSource) Label() string { return "GGUF files" }

// scanRoot is a folder to scan and which tool it belongs to.
type scanRoot struct {
	Path, Via, Provider string
}

func scanRoots() []scanRoot {
	home, _ := os.UserHomeDir()
	j := func(p ...string) string { return filepath.Join(append([]string{home}, p...)...) }
	var roots []scanRoot
	for _, d := range filepath.SplitList(os.Getenv("MODEL_DIRS")) {
		if d = strings.TrimSpace(d); d != "" {
			roots = append(roots, scanRoot{d, "", "GGUF file"})
		}
	}
	if home == "" {
		return roots
	}
	hfHub := hfHubDir()
	llamaCache := os.Getenv("LLAMA_CACHE")
	if llamaCache == "" {
		llamaCache = j(".cache", "llama.cpp")
		if runtime.GOOS == "darwin" {
			llamaCache = j("Library", "Caches", "llama.cpp")
		}
	}
	roots = append(roots,
		scanRoot{j("models"), "", "GGUF file"},
		scanRoot{j(".lmstudio", "models"), "lmstudio", "LM Studio"},
		scanRoot{j(".cache", "lm-studio", "models"), "lmstudio", "LM Studio"},
		scanRoot{hfHub, "", "Hugging Face"},
		scanRoot{llamaCache, "", "llama.cpp cache"},
		scanRoot{j("jan", "models"), "", "Jan"},
	)
	switch runtime.GOOS {
	case "darwin":
		roots = append(roots,
			scanRoot{j("Library", "Application Support", "Jan", "data", "models"), "", "Jan"},
			scanRoot{j("Library", "Application Support", "nomic.ai", "GPT4All"), "", "GPT4All"})
	case "windows":
		if ad := os.Getenv("APPDATA"); ad != "" {
			roots = append(roots, scanRoot{filepath.Join(ad, "Jan", "data", "models"), "", "Jan"})
		}
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			roots = append(roots, scanRoot{filepath.Join(lad, "nomic.ai", "GPT4All"), "", "GPT4All"})
		}
	default:
		roots = append(roots,
			scanRoot{j(".local", "share", "Jan", "data", "models"), "", "Jan"},
			scanRoot{j(".local", "share", "nomic.ai", "GPT4All"), "", "GPT4All"})
	}
	return roots
}

// hfHubDir is the Hugging Face hub cache (HF_HUB_CACHE, HF_HOME/hub, or
// ~/.cache/huggingface/hub).
func hfHubDir() string {
	if d := os.Getenv("HF_HUB_CACHE"); d != "" {
		return d
	}
	if d := os.Getenv("HF_HOME"); d != "" {
		return filepath.Join(d, "hub")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cache", "huggingface", "hub")
}

// hfCachedModel finds the cached .gguf for a llama.cpp "--hf-repo org/repo[:QUANT]"
// spec, so models loaded by repo name link to the same file the folder scan
// sees. Returns "" if it isn't cached on this machine.
func hfCachedModel(spec string) string {
	repo, quant, _ := strings.Cut(spec, ":")
	if !strings.Contains(repo, "/") || hfHubDir() == "" {
		return ""
	}
	dir := filepath.Join(hfHubDir(), "models--"+strings.ReplaceAll(repo, "/", "--"), "snapshots")
	matches, _ := filepath.Glob(filepath.Join(dir, "*", "*.gguf"))
	matches2, _ := filepath.Glob(filepath.Join(dir, "*", "*", "*.gguf")) // quant subfolders
	for _, m := range append(matches, matches2...) {
		base := strings.ToLower(filepath.Base(m))
		if strings.Contains(base, "mmproj") {
			continue
		}
		if sh := shardRe.FindStringSubmatch(base); sh != nil && sh[1] != "00001" {
			continue
		}
		if quant == "" || strings.Contains(strings.ToLower(m), strings.ToLower(quant)) {
			return m
		}
	}
	return ""
}

func (ggufSource) List(ctx context.Context) ([]Candidate, error) {
	if strings.EqualFold(os.Getenv("GGUF_SCAN"), "off") {
		return nil, errNotConfigured
	}
	var out []Candidate
	seen := map[string]bool{} // resolved paths (HF snapshots symlink into blobs)
	scanned := 0
	for _, root := range scanRoots() {
		if st, err := os.Stat(root.Path); err != nil || !st.IsDir() {
			continue
		}
		scanned++
		filepath.WalkDir(root.Path, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return nil // unreadable entry: skip, keep walking
			}
			if d.IsDir() {
				name := d.Name()
				// HF "blobs" are the unnamed targets of snapshot symlinks; Ollama blobs likewise.
				if name == "blobs" || (strings.HasPrefix(name, ".") && path != root.Path) {
					return filepath.SkipDir
				}
				if strings.Count(strings.TrimPrefix(path, root.Path), string(filepath.Separator)) > 6 {
					return filepath.SkipDir
				}
				return nil
			}
			if c, ok := ggufCandidate(path, root); ok && !seen[c.Path] {
				seen[c.Path] = true
				out = append(out, c)
			}
			return nil
		})
	}
	if scanned == 0 {
		return nil, errNotConfigured
	}
	return out, ctx.Err()
}

// sharesWord: do two names have a word of 3+ letters in common (case-insensitive)?
func sharesWord(a, b string) bool {
	words := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !(r >= 'a' && r <= 'z') }) {
			if len(w) >= 3 {
				out[w] = true
			}
		}
		return out
	}
	bw := words(b)
	for w := range words(a) {
		if bw[w] {
			return true
		}
	}
	return false
}

func ggufCandidate(path string, root scanRoot) (Candidate, bool) {
	base := filepath.Base(path)
	lower := strings.ToLower(base)
	if !strings.HasSuffix(lower, ".gguf") || strings.Contains(lower, "mmproj") {
		return Candidate{}, false
	}
	// Split models: only the first shard represents the model.
	if m := shardRe.FindStringSubmatch(base); m != nil && m[1] != "00001" {
		return Candidate{}, false
	}
	real := resolvePath(path)
	meta, err := readGGUFMeta(real)
	if err != nil {
		return Candidate{}, false // not a valid GGUF (partial download, etc.)
	}
	if meta.Type == "mmproj" || meta.Arch == "clip" || isEmbedding(base) || meta.Arch == "bert" || meta.Arch == "nomic-bert" {
		return Candidate{}, false
	}

	// Filename minus shard suffix, quant and extension
	stem := strings.TrimSuffix(shardRe.ReplaceAllString(base, ".gguf"), ".gguf")
	if loc := quantRe.FindStringIndex(strings.ReplaceAll(stem, ".", "-")); loc != nil {
		stem = stem[:loc[0]]
	}
	stem = strings.Trim(stem, "-_. ")
	name := strings.TrimSpace(meta.Name)
	if name == "" {
		name = strings.TrimSpace(strings.TrimSpace(meta.Basename + " " + meta.SizeLabel))
	}
	// Some converters leave junk in general.name ("Lmstudio Community_Nn" in
	// NVIDIA-Nemotron-3-Nano-4B-Q4_K_M.gguf). A name that shares no word with
	// the filename isn't this model's name, so the filename wins.
	if name == "" || (stem != "" && !sharesWord(name, stem)) {
		name = stem
	}
	quant := detectQuant(base) // filename is more specific (UD-Q4_K_XL vs Q4_K_M)
	if quant == "" {
		quant = detectQuant(filepath.Base(filepath.Dir(path)))
	}
	if quant == "" {
		quant = fileTypeName(meta.FileType)
	}

	var ctxNote, vision string
	if meta.Context > 0 {
		ctxNote = ctxLabel(meta.Context)
	}
	if hasMMProj(filepath.Dir(path)) {
		vision = "vision"
	}
	return Candidate{
		Key: "gguf:" + real, Path: real, Via: root.Via,
		Name: name, Provider: root.Provider, Quant: quant,
		SizeGB:   ggufSizeGB(path),
		Category: detectCategory(name + " " + base),
		Notes:    joinNotes(meta.SizeLabel, meta.Arch, ctxNote, vision),
	}, true
}

func hasMMProj(dir string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "*mmproj*.gguf"))
	return len(m) > 0
}

// resolvePath returns the absolute, symlink-free path when possible, so the
// same file reached via different routes de-duplicates.
func resolvePath(p string) string {
	if p == "" {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	if a, err := filepath.Abs(p); err == nil {
		p = a
	}
	return p
}

// ── GGUF header ──

type ggufMeta struct {
	Name, Basename, SizeLabel, Arch, Type string
	FileType                              int
	Context                               int
}

const (
	ggufUint8 = iota
	ggufInt8
	ggufUint16
	ggufInt16
	ggufUint32
	ggufInt32
	ggufFloat32
	ggufBool
	ggufString
	ggufArray
	ggufUint64
	ggufInt64
	ggufFloat64
)

var ggufScalarSize = map[uint32]int64{
	ggufUint8: 1, ggufInt8: 1, ggufBool: 1, ggufUint16: 2, ggufInt16: 2,
	ggufUint32: 4, ggufInt32: 4, ggufFloat32: 4, ggufUint64: 8, ggufInt64: 8, ggufFloat64: 8,
}

// readGGUFMeta reads just the key/value header. It stops at the tokenizer
// section (which can hold 150k+ strings) if the fields we want are already
// found; otherwise skims past it (general.file_type often comes after).
func readGGUFMeta(path string) (ggufMeta, error) {
	var meta ggufMeta
	f, err := os.Open(path)
	if err != nil {
		return meta, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64*1024)
	le := binary.LittleEndian

	var magic [4]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil || string(magic[:]) != "GGUF" {
		return meta, fmt.Errorf("not a GGUF file")
	}
	var version uint32
	binary.Read(r, le, &version)
	if version < 2 || version > 3 {
		return meta, fmt.Errorf("unsupported GGUF version %d", version)
	}
	var tensorCount, kvCount uint64
	binary.Read(r, le, &tensorCount)
	if err := binary.Read(r, le, &kvCount); err != nil {
		return meta, err
	}
	if kvCount > 1_000_000 {
		return meta, fmt.Errorf("implausible kv count %d", kvCount)
	}

	readStr := func() (string, error) {
		var n uint64
		if err := binary.Read(r, le, &n); err != nil {
			return "", err
		}
		if n > 1<<20 {
			return "", fmt.Errorf("string too long (%d)", n)
		}
		b := make([]byte, n)
		_, err := io.ReadFull(r, b)
		return string(b), err
	}
	skipStr := func() error {
		var n uint64
		if err := binary.Read(r, le, &n); err != nil {
			return err
		}
		_, err := r.Discard(int(n))
		return err
	}
	readUint := func(t uint32) (uint64, error) {
		switch t {
		case ggufUint8, ggufInt8, ggufBool:
			b, err := r.ReadByte()
			return uint64(b), err
		case ggufUint16, ggufInt16:
			var v uint16
			err := binary.Read(r, le, &v)
			return uint64(v), err
		case ggufUint32, ggufInt32:
			var v uint32
			err := binary.Read(r, le, &v)
			return uint64(v), err
		case ggufUint64, ggufInt64:
			var v uint64
			err := binary.Read(r, le, &v)
			return v, err
		}
		return 0, fmt.Errorf("not an integer type %d", t)
	}
	skipValue := func(t uint32) error {
		switch t {
		case ggufString:
			return skipStr()
		case ggufArray:
			var et uint32
			var n uint64
			binary.Read(r, le, &et)
			if err := binary.Read(r, le, &n); err != nil {
				return err
			}
			if et == ggufString {
				for i := uint64(0); i < n; i++ {
					if err := skipStr(); err != nil {
						return err
					}
				}
				return nil
			}
			sz, ok := ggufScalarSize[et]
			if !ok {
				return fmt.Errorf("unsupported array type %d", et)
			}
			_, err := r.Discard(int(sz * int64(n)))
			return err
		}
		sz, ok := ggufScalarSize[t]
		if !ok {
			return fmt.Errorf("unknown type %d", t)
		}
		_, err := r.Discard(int(sz))
		return err
	}

	meta.FileType = -1
	for i := uint64(0); i < kvCount; i++ {
		key, err := readStr()
		if err != nil {
			return meta, err
		}
		var t uint32
		if err := binary.Read(r, le, &t); err != nil {
			return meta, err
		}
		if strings.HasPrefix(key, "tokenizer.") && meta.Arch != "" && meta.FileType >= 0 && meta.Context > 0 {
			break
		}
		switch {
		case t == ggufString && (key == "general.name" || key == "general.basename" ||
			key == "general.size_label" || key == "general.architecture" || key == "general.type"):
			v, err := readStr()
			if err != nil {
				return meta, err
			}
			switch key {
			case "general.name":
				meta.Name = v
			case "general.basename":
				meta.Basename = v
			case "general.size_label":
				meta.SizeLabel = v
			case "general.architecture":
				meta.Arch = v
			case "general.type":
				meta.Type = v
			}
		case key == "general.file_type" || (meta.Arch != "" && key == meta.Arch+".context_length"):
			v, err := readUint(t)
			if err != nil {
				return meta, err
			}
			if key == "general.file_type" {
				meta.FileType = int(v)
			} else {
				meta.Context = int(v)
			}
		default:
			if err := skipValue(t); err != nil {
				return meta, err
			}
		}
	}
	return meta, nil
}

// fileTypeName maps llama.cpp's general.file_type (enum llama_ftype).
func fileTypeName(ft int) string {
	names := map[int]string{
		0: "F32", 1: "F16", 2: "Q4_0", 3: "Q4_1", 7: "Q8_0", 8: "Q5_0", 9: "Q5_1",
		10: "Q2_K", 11: "Q3_K_S", 12: "Q3_K_M", 13: "Q3_K_L", 14: "Q4_K_S", 15: "Q4_K_M",
		16: "Q5_K_S", 17: "Q5_K_M", 18: "Q6_K", 19: "IQ2_XXS", 20: "IQ2_XS", 21: "Q2_K_S",
		22: "IQ3_XS", 23: "IQ3_XXS", 24: "IQ1_S", 25: "IQ4_NL", 26: "IQ3_S", 27: "IQ3_M",
		28: "IQ2_S", 29: "IQ2_M", 30: "IQ4_XS", 31: "IQ1_M", 32: "BF16", 36: "TQ1_0",
		37: "TQ2_0", 38: "MXFP4",
	}
	return names[ft]
}
