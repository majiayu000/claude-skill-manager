package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/majiayu000/claude-skill-manager/pkg/styles"
)

func TestInfoFileListingAvoidsPerFileStat(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	skill := filepath.Join(home, ".claude", "skills", "fixture")
	if err := os.MkdirAll(skill, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: fixture\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for d := 0; d < 8; d++ {
		dir := filepath.Join(skill, fmt.Sprintf("目录-%02d", d))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 128; i++ {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file-%03d.txt", i)), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, dir := range []string{"zz-last-empty", "aa-empty", "nested/empty"} {
		if err := os.MkdirAll(filepath.Join(skill, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	blocked := filepath.Join(skill, "unreadable")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "child"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(blocked, 0700); err != nil {
			t.Errorf("restore directory permissions: %v", err)
		}
	})
	// Preserve the old traversal's lexical order and symlink-as-file semantics
	// when symlinks are supported by the host.
	_ = os.Symlink(filepath.Join(skill, "目录-00"), filepath.Join(skill, "link"))
	_ = os.Symlink(filepath.Join(skill, "missing"), filepath.Join(skill, "dangling"))

	var want strings.Builder
	legacyWalk := func(w io.Writer) error {
		return filepath.Walk(skill, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if path == skill {
				return nil
			}
			rel, err := filepath.Rel(skill, path)
			if err != nil {
				return err
			}
			if info.IsDir() {
				_, err = fmt.Fprintf(w, "  %s %s/\n", styles.IconFolder, rel)
			} else {
				_, err = fmt.Fprintf(w, "  %s %s\n", styles.IconFile, rel)
			}
			return err
		})
	}
	if err := legacyWalk(&want); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(home, "stdout-")
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = out
	defer func() {
		os.Stdout = old
		if err := out.Close(); err != nil {
			t.Errorf("close output: %v", err)
		}
	}()
	infoCmd.Run(infoCmd, []string{"fixture"})
	got, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(got), want.String()+"\n") {
		t.Fatal("file listing differs from legacy lexical walk")
	}
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Stdout = old
		if err := sink.Close(); err != nil {
			t.Errorf("close sink: %v", err)
		}
	}()
	os.Stdout = sink
	alloc := testing.AllocsPerRun(5, func() {
		infoCmd.Run(infoCmd, []string{"fixture"})
	})
	legacy := testing.AllocsPerRun(5, func() {
		if err := legacyWalk(sink); err != nil {
			t.Fatal(err)
		}
	})
	t.Logf("info on 1024 files: %.0f allocs/op; legacy listing alone %.0f", alloc, legacy)
	if alloc > legacy-512 {
		t.Fatalf("extra per-file metadata allocations: %.0f (legacy listing %.0f)", alloc, legacy)
	}
}
