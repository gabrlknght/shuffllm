package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeGGUF builds a minimal GGUF v3 header with the given key/values.
// Values: string, uint32, []string (string array), []int32 (int32 array).
func writeGGUF(t *testing.T, path string, kvs [][2]interface{}) {
	t.Helper()
	var b bytes.Buffer
	le := binary.LittleEndian
	str := func(s string) { binary.Write(&b, le, uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	binary.Write(&b, le, uint32(3))
	binary.Write(&b, le, uint64(0))
	binary.Write(&b, le, uint64(len(kvs)))
	for _, kv := range kvs {
		str(kv[0].(string))
		switch v := kv[1].(type) {
		case string:
			binary.Write(&b, le, uint32(ggufString))
			str(v)
		case uint32:
			binary.Write(&b, le, uint32(ggufUint32))
			binary.Write(&b, le, v)
		case []string:
			binary.Write(&b, le, uint32(ggufArray))
			binary.Write(&b, le, uint32(ggufString))
			binary.Write(&b, le, uint64(len(v)))
			for _, s := range v {
				str(s)
			}
		case []int32:
			binary.Write(&b, le, uint32(ggufArray))
			binary.Write(&b, le, uint32(ggufInt32))
			binary.Write(&b, le, uint64(len(v)))
			binary.Write(&b, le, v)
		}
	}
	if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestReadGGUFMeta(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "m.gguf")
	vocab := make([]string, 50000)
	for i := range vocab {
		vocab[i] = "tok"
	}
	writeGGUF(t, p, [][2]interface{}{
		{"general.architecture", "qwen3"},
		{"general.name", "Qwen3 8B"},
		{"general.size_label", "8B"},
		{"some.int_array", []int32{1, 2, 3}},
		{"qwen3.context_length", uint32(40960)},
		{"general.file_type", uint32(15)},
		{"tokenizer.ggml.tokens", vocab},
	})
	m, err := readGGUFMeta(p)
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "Qwen3 8B" || m.Arch != "qwen3" || m.SizeLabel != "8B" || m.Context != 40960 || fileTypeName(m.FileType) != "Q4_K_M" {
		t.Fatalf("got %+v", m)
	}
}

func TestReadGGUFMetaRejectsJunk(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.gguf")
	os.WriteFile(p, []byte("not a model"), 0644)
	if _, err := readGGUFMeta(p); err == nil {
		t.Fatal("expected error for non-GGUF file")
	}
}

func TestGGUFCandidateSkipsProjectorsAndShards(t *testing.T) {
	dir := t.TempDir()
	model := [][2]interface{}{{"general.architecture", "llama"}, {"general.name", "Tiny"}}
	writeGGUF(t, filepath.Join(dir, "Tiny-Q8_0.gguf"), model)
	writeGGUF(t, filepath.Join(dir, "mmproj-F16.gguf"), [][2]interface{}{{"general.architecture", "clip"}})
	writeGGUF(t, filepath.Join(dir, "Big-Q4_K_M-00001-of-00002.gguf"), model)
	writeGGUF(t, filepath.Join(dir, "Big-Q4_K_M-00002-of-00002.gguf"), model)

	root := scanRoot{dir, "", "GGUF file"}
	var got []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if c, ok := ggufCandidate(filepath.Join(dir, e.Name()), root); ok {
			got = append(got, filepath.Base(c.Path)+"|"+c.Quant+"|"+c.Notes)
		}
	}
	want := "Big-Q4_K_M-00001-of-00002.gguf|Q4_K_M|llama · vision,Tiny-Q8_0.gguf|Q8_0|llama · vision"
	if strings.Join(got, ",") != want {
		t.Fatalf("got  %v\nwant %v", strings.Join(got, ","), want)
	}
}

// Opt-in: GGUF_REAL=/path/to/models go test -run Real -v
func TestReadGGUFMetaRealFiles(t *testing.T) {
	dir := os.Getenv("GGUF_REAL")
	if dir == "" {
		t.Skip("set GGUF_REAL to a folder of .gguf files")
	}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".gguf") {
			return nil
		}
		start := time.Now()
		m, err := readGGUFMeta(resolvePath(p))
		t.Logf("%-70s %6s err=%v name=%q arch=%s type=%q ft=%s ctx=%d size=%s",
			strings.TrimPrefix(p, dir), time.Since(start).Round(time.Millisecond), err, m.Name, m.Arch, m.Type, fileTypeName(m.FileType), m.Context, m.SizeLabel)
		return nil
	})
}

func TestJunkGeneralName(t *testing.T) {
	cases := []struct {
		name, stem string
		keep       bool
	}{
		{"Lmstudio Community_Nn", "NVIDIA-Nemotron-3-Nano-4B", false}, // a converter's leftover
		{"Qwen3 30B A3B", "Qwen3-30B-A3B", true},
		{"Gemma 4 26B A4B It", "gemma-4-26B-A4B-it", true},
		{"Meta Llama 3.1 8B Instruct", "Meta-Llama-3.1-8B-Instruct", true},
		{"DeepSeek R1 Distill Qwen 7B", "DeepSeek-R1-Distill-Qwen-7B", true},
		{"Models", "Mistral-Small-3.2-24B-Instruct-2506", false},
	}
	for _, c := range cases {
		if got := sharesWord(c.name, c.stem); got != c.keep {
			t.Errorf("sharesWord(%q, %q) = %v, want %v", c.name, c.stem, got, c.keep)
		}
	}
}
