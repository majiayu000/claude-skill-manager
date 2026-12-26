package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestListSingleDirectorySnapshot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".claude", "skills")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	const count = 1024
	for i := 0; i < count; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("note-%04d.txt", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var got []Skill
	n := testing.AllocsPerRun(10, func() {
		var err error
		got, err = List()
		if err != nil {
			t.Fatal(err)
		}
	})
	if len(got) != 0 {
		t.Fatalf("unexpected skills: %v", got)
	}
	t.Logf("List allocation count for %d ordinary non-skill entries: %.0f", count, n)
	if n >= 3100 {
		t.Fatalf("List allocated %.0f times; redundant directory scan", n)
	}
}
