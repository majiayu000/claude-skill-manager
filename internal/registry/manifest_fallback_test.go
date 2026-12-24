package registry

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCategoryAndSearchManifestPlainFallback(t *testing.T) {
	for _, kind := range []string{"category", "search"} {
		for _, scenario := range []string{"missing-gzip", "bad-crc", "valid-gzip", "plain-only", "both-bad"} {
			t.Run(kind+"/"+scenario, func(t *testing.T) {
				fresh := `{"skills":[{"name":"fresh"}]}`
				stale := `{"skills":[{"name":"stale","description":"stale metadata"}]}`
				manifest := `{"parts":[{"gzip_path":"part.gz","path":"part.json"}]}`
				if kind == "search" {
					fresh = `{"s":[{"n":"fresh"}]}`
					stale = `{"s":[{"n":"stale","d":"stale metadata"}]}`
					manifest = `{"shards":[{"gzip_path":"part.gz","path":"part.json"}]}`
				}
				if scenario == "plain-only" {
					if kind == "search" {
						manifest = `{"shards":[{"path":"part.json"}]}`
					} else {
						manifest = `{"parts":[{"path":"part.json"}]}`
					}
				}
				gz := artifactGzip(t, stale)
				if scenario == "bad-crc" || scenario == "both-bad" {
					gz[len(gz)-8] ^= 1
				}
				var plainRequests atomic.Int32
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					switch r.URL.Path {
					case "/manifest.json":
						writeJSON(t, w, manifest)
					case "/part.gz":
						if scenario == "missing-gzip" {
							http.NotFound(w, r)
						} else {
							_, _ = w.Write(gz)
						}
					case "/part.json":
						plainRequests.Add(1)
						if scenario == "both-bad" {
							http.NotFound(w, r)
						} else {
							writeJSON(t, w, fresh)
						}
					default:
						http.NotFound(w, r)
					}
				}))
				defer srv.Close()
				var name, desc string
				var err error
				if kind == "search" {
					var got *SearchIndex
					got, err = fetchSearchIndexFromManifest(srv.URL, "manifest.json", "", 0)
					if err == nil {
						if got.TotalCount != 1 || len(got.Skills) != 1 {
							t.Fatalf("wrong search count: %+v", got)
						}
						name, desc = got.Skills[0].Name, got.Skills[0].Description
					}
				} else {
					var got *Category
					got, err = fetchCategoryFromManifest(srv.URL, "manifest.json")
					if err == nil {
						if got.Count != 1 || len(got.Skills) != 1 {
							t.Fatalf("wrong category count: %+v", got)
						}
						name, desc = got.Skills[0].Name, got.Skills[0].Description
					}
				}
				if scenario == "both-bad" {
					if err == nil || plainRequests.Load() != 1 {
						t.Fatalf("expected both artifacts to fail, got %v, plain requests=%d", err, plainRequests.Load())
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if scenario == "valid-gzip" {
					if name != "stale" || desc != "stale metadata" || plainRequests.Load() != 0 {
						t.Fatalf("valid gzip should win: %q %q, plain requests=%d", name, desc, plainRequests.Load())
					}
				} else if name != "fresh" || desc != "" || plainRequests.Load() != 1 {
					t.Fatalf("plain artifact should win without leaked fields: %q %q, plain requests=%d", name, desc, plainRequests.Load())
				}
			})
		}
	}
}
