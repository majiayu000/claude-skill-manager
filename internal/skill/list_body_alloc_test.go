package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListAvoidsCopyingMarkdownBody(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".claude", "skills", "large")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	const bodyBytes = 1 << 20
	doc := "\ufeff---\r\nname: example\r\ndescription: |\r\n  first\r\n  second\r\n...\t\r\n" + strings.Repeat("x", bodyBytes)
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	var got []Skill
	var err error
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			got, err = List()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	if len(got) != 1 || got[0].Name != "example" || got[0].Description != "first\nsecond" || got[0].Path != dir {
		t.Fatalf("unexpected installed metadata: %+v", got)
	}
	t.Logf("public List: %d allocated bytes/op, %d allocs/op", result.AllocedBytesPerOp(), result.AllocsPerOp())
	if result.AllocedBytesPerOp() >= bodyBytes+bodyBytes/4 {
		t.Fatalf("List retains another copy of the Markdown body: %s", fmt.Sprint(result.AllocedBytesPerOp()))
	}
}
