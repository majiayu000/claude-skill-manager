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
	data := []byte(document)
	var block []byte
	var ok bool
	allocs := testing.AllocsPerRun(20, func() {
		block, ok = extractFrontMatter(data)
	})
	if !ok || string(block) != strings.TrimSuffix(header, "\n") {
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
		if got, ok := extractFrontMatter([]byte(tc.text)); string(got) != tc.want || ok != tc.ok {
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

// Compare byte extraction with the established string delimiter semantics,
// including malformed UTF-8 and whitespace that must not count as delimiters.
func TestByteFrontMatterMatchesStringOracle(t *testing.T) {
	legacy := func(text string) (string, bool) {
		text = strings.TrimPrefix(text, "\ufeff")
		first, block, more := strings.Cut(text, "\n")
		if !more || strings.TrimRight(first, " \t\r") != "---" {
			return "", false
		}
		for remaining := block; ; {
			line, next, more := strings.Cut(remaining, "\n")
			switch strings.TrimRight(line, " \t\r") {
			case "---", "...":
				return strings.TrimSuffix(block[:len(block)-len(remaining)], "\n"), true
			}
			if !more {
				return "", false
			}
			remaining = next
		}
	}
	starts := []string{"---", "--- \r", "\ufeff---", " ---", "...", "\xff---", "---\u00a0"}
	lines := []string{"", "name: x", "描述: 示例", "  ---", "---", "...\r", "...\t", "---suffix", "\xff", "---\u00a0", "\r", "...\xff", "name: ---"}
	endings := []string{"", "\n", "\n---", "\n...\r\nbody", "\n\xff\n---\n"}
	for _, start := range starts {
		for _, a := range lines {
			for _, b := range lines {
				for _, end := range endings {
					text := start + "\n" + a + "\n" + b + end
					want, ok := legacy(text)
					got, found := extractFrontMatter([]byte(text))
					if string(got) != want || found != ok {
						t.Fatalf("%q: %q %t != %q %t", text, got, found, want, ok)
					}
				}
			}
		}
	}
	t.Logf("%d delimiter byte/string parity cases", len(starts)*len(lines)*len(lines)*len(endings))
}
