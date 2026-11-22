package main

import (
	"reflect"
	"testing"
)

func TestDetectCaps(t *testing.T) {
	cases := []struct {
		name, cat, notes string
		want             []string
	}{
		{"gemma3:12b", "general", "128K ctx, gemma3, vision", []string{"vision"}},
		{"deepseek-r1:14b", "reasoning", "", []string{"thinking", "reasoning"}},
		{"Qwen3-Coder-30B", "coder", "", []string{"coding"}},
		{"QwQ-32B", "general", "", []string{"thinking", "reasoning"}},
		{"Phi-4-mini-reasoning", "reasoning", "", []string{"reasoning"}},
		{"llama3.2", "general", "supervision notes", []string{}}, // "supervision" isn't "vision"
		{"r10-model", "general", "", []string{}},                 // "r10" isn't "r1"
	}
	for _, c := range cases {
		got := detectCaps(c.name, c.cat, c.notes)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("detectCaps(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCleanCaps(t *testing.T) {
	got := cleanCaps([]string{"Reasoning", "vision", "bogus", "vision", " coding "})
	want := []string{"vision", "coding", "reasoning"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cleanCaps = %v, want %v", got, want)
	}
	if s := joinCaps(nil); s != "" {
		t.Errorf("joinCaps(nil) = %q", s)
	}
	if got := splitCaps(""); got == nil || len(got) != 0 {
		t.Errorf("splitCaps(\"\") = %#v, want empty slice", got)
	}
}
