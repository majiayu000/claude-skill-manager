package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFrontMatterDoesNotAllocateForMarkdownBody(t *testing.T) {
	const header = "name: sample\ndescription: |\n  first\n  --- in text\n"
	document := "\ufeff---\r\n" + header + "...\t\r\n" + strings.Repeat("body line\n", 65536)
	var block string
	var ok bool
	allocs := testing.AllocsPerRun(20, func() {
		block, ok = extractFrontMatter(document)
	})
	if !ok || block != strings.TrimSuffix(header, "\n") {
		t.Fatalf("unexpected metadata: %q %t", block, ok)
	}
	t.Logf("allocations per extract: %.0f", allocs)
	if allocs != 0 {
		t.Fatalf("extract allocated %.0f times for an existing substring", allocs)
	}
}

func TestExtractFrontMatterDelimiterBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text, want string
		ok         bool
	}{
		{"---\n---", "", true},
		{"---\n\n...\n", "", true},
		{"---\n\n\n---\n", "\n", true},
		{"---\r\nname: one\r\n...\r", "name: one\r", true},
		{"\ufeff--- \t\nname: x\n  ---\n...\t", "name: x\n  ---", true},
		{"---\nname: a\n---suffix\n", "", false},
		{" ---\nname: a\n---", "", false},
		{"---", "", false},
	} {
		if got, ok := extractFrontMatter(tc.text); got != tc.want || ok != tc.ok {
			t.Fatalf("input %q: got %q %t; want %q %t", tc.text, got, ok, tc.want, tc.ok)
		}
	}
}

func BenchmarkParseSkillMdLongBody(b *testing.B) {
	path := filepath.Join(b.TempDir(), "SKILL.md")
	document := "---\nname: sample\ndescription: sample\n---\n" + strings.Repeat("body line\n", 65536)
	if err := os.WriteFile(path, []byte(document), 0600); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		meta, err := parseSkillMd(path)
		if err != nil || meta.Name != "sample" || meta.Description != "sample" {
			b.Fatalf("invalid metadata: %+v %v", meta, err)
		}
	}
}
