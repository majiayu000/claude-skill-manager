package skill

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalDirectoryDocumentIsNotInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".claude", "skills")
	for _, name := range []string{"malformed", "symlinked"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
		if name == "malformed" {
			if err := os.Mkdir(filepath.Join(dir, "SKILL.md"), 0755); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := os.Symlink(".", filepath.Join(dir, "SKILL.md")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
		}
	}
	good := filepath.Join(root, "valid")
	if err := os.MkdirAll(good, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(good, "SKILL.md"), []byte("---\nname: valid\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "valid" {
		t.Errorf("unexpected skills: %v", list)
	}
	for _, name := range []string{"malformed", "symlinked"} {
		if Exists(name) {
			t.Errorf("%s falsely installed", name)
		}
		if s, err := Get(name); err != nil || s != nil {
			t.Errorf("Get(%s)=%v,%v", name, s, err)
		}
		if err := Remove(name); !os.IsNotExist(err) {
			t.Errorf("Remove(%s)=%v", name, err)
		}
		if b, err := os.ReadFile(filepath.Join(root, name, "keep.txt")); err != nil || string(b) != "keep" {
			t.Errorf("unrelated data lost: %q %v", b, err)
		}
	}
	if !Exists("valid") {
		t.Error("valid skill missing")
	}
	if err := Remove("valid"); err != nil {
		t.Error(err)
	}
}

func TestRecoveryPrefersActualDocument(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".claude", "skills")
	good := filepath.Join(root, ".demo.backup-1")
	bad := filepath.Join(root, ".demo.backup-2")
	if err := os.MkdirAll(good, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(good, "SKILL.md"), []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(bad, "SKILL.md"), 0755); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := os.Chtimes(good, now.Add(-time.Hour), now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(bad, now, now); err != nil {
		t.Fatal(err)
	}
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "demo" {
		t.Errorf("unexpected recovery: %v", list)
	}
	if b, err := os.ReadFile(filepath.Join(root, "demo", "SKILL.md")); err != nil || string(b) != "original" {
		t.Errorf("wrong recovered backup: %q %v", b, err)
	}
	if _, err := os.Stat(bad); err != nil {
		t.Errorf("invalid backup not retained: %v", err)
	}
}
