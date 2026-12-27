package github

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A directory called SKILL.md is not the document required by the installer.
// A failed forced reinstall must keep the existing installation intact.
func TestDownloadAndExtractRequiresSkillDocument(t *testing.T) {
	for _, prefix := range []string{"", "skills/docx/"} {
		for _, shape := range []string{"empty-directory", "directory-with-file", "document"} {
			for _, replace := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s%s/replace=%t", prefix, shape, replace), func(t *testing.T) {
					home := t.TempDir()
					t.Setenv("HOME", home)
					dest := filepath.Join(home, ".claude", "skills", "docx")
					if replace {
						if err := os.MkdirAll(dest, 0755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("original"), 0644); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(dest, "notes.txt"), []byte("keep"), 0644); err != nil {
							t.Fatal(err)
						}
					}
					files := map[string]string{"repo-main/": ""}
					doc := "repo-main/" + prefix + "SKILL.md"
					switch shape {
					case "empty-directory":
						files[doc+"/"] = ""
					case "directory-with-file":
						files[doc+"/README.md"] = "not a skill document"
					case "document":
						files[doc] = "replacement"
					}
					archive, err := os.ReadFile(writeTestZip(t, files))
					if err != nil {
						t.Fatal(err)
					}
					oldClient := downloadClient
					downloadClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						if r.URL.Path != "/owner/repo/archive/refs/heads/main.zip" {
							t.Fatalf("unexpected archive request: %s", r.URL)
						}
						return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(archive)), Header: make(http.Header)}, nil
					})}
					t.Cleanup(func() { downloadClient = oldClient })
					info := &RepoInfo{Owner: "owner", Repo: "repo", Branch: "main", Path: strings.TrimSuffix(prefix, "/")}
					installed, err := DownloadAndExtract(info, "docx", ExtractOptions{AllowReplace: replace})
					if shape == "document" {
						if err != nil || installed != dest {
							t.Fatalf("valid document install failed: %q %v", installed, err)
						}
						body, err := os.ReadFile(filepath.Join(dest, "SKILL.md"))
						if err != nil || string(body) != "replacement" {
							t.Fatalf("wrong installed document: %q %v", body, err)
						}
					} else {
						if err == nil || installed != "" {
							t.Errorf("directory accepted as SKILL.md: %q %v", installed, err)
						}
						if replace {
							for name, want := range map[string]string{"SKILL.md": "original", "notes.txt": "keep"} {
								body, err := os.ReadFile(filepath.Join(dest, name))
								if err != nil || string(body) != want {
									t.Errorf("existing %s changed: %q %v", name, body, err)
								}
							}
						} else if _, err := os.Stat(dest); !os.IsNotExist(err) {
							t.Errorf("invalid install left a destination: %v", err)
						}
					}
					entries, err := os.ReadDir(filepath.Dir(dest))
					if err != nil {
						t.Fatal(err)
					}
					for _, entry := range entries {
						if strings.HasPrefix(entry.Name(), ".docx.") {
							t.Errorf("temporary install directory leaked: %s", entry.Name())
						}
					}
				})
			}
		}
	}
}
