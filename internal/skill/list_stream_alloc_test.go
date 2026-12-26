package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListDoesNotReadCompleteMarkdownBody(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude", "skills", "large")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	const bodyBytes = 4 << 20
	doc := "\ufeff---\r\nname: sample\r\ndescription: |\r\n  first\r\n  second\r\n...\t\r\n" + strings.Repeat("x", bodyBytes)
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	var got []Skill
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			var err error
			got, err = List()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	if len(got) != 1 || got[0].Name != "sample" || got[0].Description != "first\nsecond" || got[0].Path != dir {
		t.Fatalf("unexpected installed metadata: %+v", got)
	}
	t.Logf("public List: %d allocated bytes/op, %d allocs/op", result.AllocedBytesPerOp(), result.AllocsPerOp())
	if result.AllocedBytesPerOp() >= 128<<10 {
		t.Fatalf("List allotted %d bytes for a tiny metadata block followed by a 4 MiB body", result.AllocedBytesPerOp())
	}
}

func TestStreamFrontMatterMatchesByteOracle(t *testing.T) {
	starts := []string{"---", "--- \t\r", "\ufeff---", " ---", "...", "\xff---", "---\u00a0", "---" + strings.Repeat(" ", 512), "---" + strings.Repeat("\t", 1025) + "x"}
	lines := []string{"", "name: x", "描述: 示例", "  ---", "---", "...\r", "...\t", "---suffix", "\xff", "---\u00a0", "\r", "...\xff", "name: ---", "name: " + strings.Repeat("x", 510), "name: " + strings.Repeat("界", 1366), "..." + strings.Repeat(" ", 511), "..." + strings.Repeat(" ", 512) + "x"}
	endings := []string{"", "\n", "\n---", "\n...\r\nbody", "\n\xff\n---\n"}
	for _, start := range starts {
		for _, a := range lines {
			for _, b := range lines {
				for _, end := range endings {
					text := start + "\n" + a + "\n" + b + end
					want, ok := extractFrontMatter([]byte(text))
					got, found, err := readFrontMatter(strings.NewReader(text))
					if err != nil || string(got) != string(want) || found != ok {
						t.Fatalf("len %d, input prefix %.30q: got %q %t %v; want %q %t", len(text), text, got, found, err, want, ok)
					}
				}
			}
		}
	}
	for _, text := range []string{"---", "\ufeff---", "---" + strings.Repeat(" ", 2000), "---\n---", "---\n---" + strings.Repeat(" ", 1000), "---\n---" + strings.Repeat(" ", 1000) + "x"} {
		want, ok := extractFrontMatter([]byte(text))
		got, found, err := readFrontMatter(strings.NewReader(text))
		if err != nil || string(got) != string(want) || found != ok {
			t.Fatalf("EOF case len %d: got %q %t %v; want %q %t", len(text), got, found, err, want, ok)
		}
	}
	t.Logf("%d delimiter combinations plus EOF edges matched", len(starts)*len(lines)*len(lines)*len(endings))
}

type byteCountingReader struct {
	source *strings.Reader
	read   int
}

func (r *byteCountingReader) Read(dst []byte) (int, error) {
	n, err := r.source.Read(dst)
	r.read += n
	return n, err
}

func TestStreamFrontMatterStopsBeforeBody(t *testing.T) {
	for _, tc := range []struct {
		name, header, want string
		found              bool
	}{
		{"complete", "---\nname: sample\n...\n", "name: sample", true},
		{"no front matter", "# Ordinary Markdown ", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &byteCountingReader{source: strings.NewReader(tc.header + strings.Repeat("x", 4<<20))}
			got, found, err := readFrontMatter(reader)
			if err != nil || found != tc.found || string(got) != tc.want || reader.read > 512 {
				t.Fatalf("metadata %q %t %v, bytes read %d", got, found, err, reader.read)
			}
		})
	}
}

func TestParseSkillMdFallsBackForLargeAndUnclosedMetadata(t *testing.T) {
	const size = 2 << 20
	for _, tc := range []struct{ name, doc, want string }{
		{"large valid", "---\nname: " + strings.Repeat("x", size) + "\n---\nbody", strings.Repeat("x", size)},
		{"large unclosed", "---\nname: " + strings.Repeat("x", size), ""},
		{"large closing delimiter", "---\nname: sample\n---" + strings.Repeat(" ", size), "sample"},
		{"long first line", "# " + strings.Repeat("x", size), ""},
		{"long opening delimiter", "---" + strings.Repeat(" ", size) + "\nname: sample\n---", "sample"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta, err := parseSkillMd(writeSkillMd(t, tc.doc))
			if err != nil || meta.Name != tc.want || meta.Description != "" {
				t.Fatalf("unexpected metadata name length %d: %v", len(meta.Name), err)
			}
		})
	}
}
