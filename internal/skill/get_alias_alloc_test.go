package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestGetDoesNotCopyAmbiguousAliases(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := filepath.Join(home, ".claude", "skills")
	for i := 0; i < 512; i++ {
		dir := filepath.Join(root, fmt.Sprintf("entry-%04d", i))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: shared\ndescription: fixture\n---\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	baseline := testing.AllocsPerRun(5, func() {
		got, err := List()
		if err != nil || len(got) != 512 {
			t.Fatalf("List: %d, %v", len(got), err)
		}
	})
	actual := testing.AllocsPerRun(5, func() {
		got, err := Get("shared")
		if err != nil || got != nil {
			t.Fatalf("Get ambiguous: %v, %v", got, err)
		}
	})
	t.Logf("public List %.0f and ambiguous Get %.0f allocations", baseline, actual)
	if actual > baseline+2 {
		t.Fatalf("Get allocates additional alias storage: %.0f", actual-baseline)
	}

	// Keep a single matching alias in a large listing; the returned Skill
	// must not require another growing match list.
	for i := 1; i < 512; i++ {
		dir := filepath.Join(root, fmt.Sprintf("entry-%04d", i))
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: different\ndescription: fixture\n---\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	baseline = testing.AllocsPerRun(5, func() {
		got, err := List()
		if err != nil || len(got) != 512 {
			t.Fatalf("List: %d, %v", len(got), err)
		}
	})
	expectedPath := filepath.Join(root, "entry-0000")
	actual = testing.AllocsPerRun(5, func() {
		got, err := Get("shared")
		if err != nil || got == nil || got.Name != "shared" || got.Path != expectedPath {
			t.Fatalf("Get unique: %v, %v", got, err)
		}
	})
	t.Logf("public List %.0f and unique Get %.0f allocations", baseline, actual)
	if actual > baseline+2 {
		t.Fatalf("Get allocates additional alias storage: %.0f", actual-baseline)
	}
	// Restore ambiguity for the directory precedence assertion.
	if err := os.WriteFile(filepath.Join(root, "entry-0001", "SKILL.md"), []byte("---\nname: shared\ndescription: fixture\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}

	// Exact directory name wins even after many ambiguous aliases.
	dir := filepath.Join(root, "shared")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: other\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Get("shared")
	if err != nil || got == nil || got.Path != dir || got.Name != "other" {
		t.Fatalf("directory precedence: %v, %v", got, err)
	}
}
