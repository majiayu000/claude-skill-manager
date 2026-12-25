package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/majiayu000/claude-skill-manager/internal/config"
	"github.com/majiayu000/claude-skill-manager/internal/registry"
	"github.com/majiayu000/claude-skill-manager/internal/ui"
)

func TestSearchTagPreviewAvoidsJoiningUnshownTags(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	if err := os.WriteFile(filepath.Join(home, ".skrc"), []byte(`{"registry":"http://127.0.0.1:1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	tags := []string{"first", strings.Repeat("界", 1<<18), strings.Repeat("🚀", 1<<18)}
	idx := registry.SearchIndex{TotalCount: 1, Skills: []registry.SearchIndexEntry{{Name: "fixture", Tags: tags, Install: "owner/repo"}}}
	data, err := json.Marshal(idx)
	if err != nil {
		t.Fatal(err)
	}
	path := config.SearchIndexCachePath()
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(home, "stdout-")
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = old; _ = f.Close() }()
	searchRegistry("fixture")
	out, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), ui.TruncatePreview(strings.Join(tags, ", "), 50)) {
		t.Fatalf("unexpected preview: %s", out)
	}
	base := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			s, source, e := registry.SearchWithSource("fixture")
			if e != nil || len(s) != 1 || source != registry.RegistrySourceCache {
				b.Fatalf("cache fixture failed: %v %v", source, e)
			}
		}
	})
	// Avoid growing the fixture output file during the allocation run.
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := sink.Close(); err != nil {
			t.Errorf("close stdout sink: %v", err)
		}
	}()
	os.Stdout = sink
	got := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			searchRegistry("fixture")
		}
	})
	delta := got.AllocedBytesPerOp() - base.AllocedBytesPerOp()
	t.Logf("public search B/op %d, registry-only %d, rendering delta %d", got.AllocedBytesPerOp(), base.AllocedBytesPerOp(), delta)
	if delta > int64(len(data)/4) {
		t.Fatalf("preview allocated a large unshown joined tag string: %d bytes", delta)
	}
}

func TestSearchTagPreviewMatchesJoinedOracle(t *testing.T) {
	for _, prefix := range []string{"x", "界", "🚀", "a\u0301", "\xff", "\x80"} {
		for n := 0; n < 90; n++ {
			for _, suffix := range [][]string{nil, {""}, {"界", "z"}, {"", "", "🚀"}, {strings.Repeat("界", 32)}} {
				tags := append([]string{strings.Repeat(prefix, n)}, suffix...)
				want := ui.TruncatePreview(strings.Join(tags, ", "), 50)
				if got := previewSearchTags(tags); got != want {
					t.Fatalf("tags=%q got=%q want=%q", tags, got, want)
				}
			}
		}
	}
	if previewSearchTags(nil) != "" {
		t.Fatal("empty list must be empty")
	}
}
