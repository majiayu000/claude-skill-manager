package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/majiayu000/claude-skill-manager/internal/registry"
)

func TestSearchPreviewsPreserveUTF8(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	desc := strings.Repeat("🚀", 24)
	tags := strings.Repeat("界", 24)
	s := registry.Skill{Name: "fixture", Description: desc, Tags: []string{tags}, Install: "owner/repo"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload any
		switch r.URL.Path {
		case "/docs/featured.json":
			payload = registry.Featured{Count: 1, Skills: []registry.Skill{s}}
		case "/docs/categories/test.json":
			payload = registry.Category{Category: "test", Count: 1, Skills: []registry.Skill{s}}
		case "/docs/search-index.json":
			payload = registry.SearchIndex{TotalCount: 1, Skills: []registry.SearchIndexEntry{{Name: s.Name, Description: desc, Tags: s.Tags, Install: s.Install}}}
		default:
			http.NotFound(w, r)
			return
		}
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	config, err := json.Marshal(map[string]string{"registry": server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(home, ".skrc"), config, 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		run       func()
		prefix    string
		tagPrefix string
	}{
		{"popular", showFeaturedSkills, strings.Repeat("🚀", 14) + "...", ""},
		{"category", func() { showByCategory("test") }, strings.Repeat("🚀", 14) + "...", ""},
		{"keyword", func() { searchRegistry("fixture") }, strings.Repeat("🚀", 16) + "...", strings.Repeat("界", 15) + "..."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := os.CreateTemp(home, "stdout-")
			if err != nil {
				t.Fatal(err)
			}
			prev := os.Stdout
			func() {
				os.Stdout = f
				defer func() {
					os.Stdout = prev
					if err := f.Close(); err != nil {
						t.Errorf("close stdout fixture: %v", err)
					}
				}()
				tc.run()
			}()
			output, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if !utf8.Valid(output) {
				t.Fatal("preview contains invalid UTF-8")
			}
			if !strings.Contains(string(output), tc.prefix) || (tc.tagPrefix != "" && !strings.Contains(string(output), tc.tagPrefix)) {
				t.Fatalf("preview lost complete-character prefix: %q", output)
			}
		})
	}
}
