package registry

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"
)

func artifactGzip(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	if _, err := gz.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestArtifactRequiresCompleteJSON(t *testing.T) {
	valid := `{"skills":[{"name":"one"}]}`
	corrupt := artifactGzip(t, valid)
	corrupt[len(corrupt)-8] ^= 1
	truncated := artifactGzip(t, valid)
	truncated = truncated[:len(truncated)-4]
	for _, tc := range []struct {
		name, path string
		body       []byte
		want       bool
	}{
		{"plain", ".json", []byte(valid), true},
		{"plain whitespace", ".json", []byte(valid + " \n\t\r"), true},
		{"plain extra object", ".json", []byte(valid + "{}"), false},
		{"plain trailing garbage", ".json", []byte(valid + "!"), false},
		{"gzip", ".gz", artifactGzip(t, valid), true},
		{"gzip whitespace", ".gz", artifactGzip(t, valid+" \n"), true},
		{"gzip crc invalid", ".gz", corrupt, false},
		{"gzip trailer truncated", ".gz", truncated, false},
		{"gzip trailing object", ".gz", artifactGzip(t, valid+"{}"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(tc.body) }))
			defer srv.Close()
			var payload Registry
			err := fetchJSON(srv.URL+"/artifact"+tc.path, &payload)
			if (err == nil) != tc.want {
				t.Fatalf("success=%v want=%v: %v", err == nil, tc.want, err)
			}
			if tc.want && (len(payload.Skills) != 1 || payload.Skills[0].Name != "one") {
				t.Fatalf("bad payload %+v", payload)
			}
		})
	}
}

func TestRegistryCorruptGzipDoesNotPollutePlainFallback(t *testing.T) {
	bad := artifactGzip(t, `{"skills":[{"name":"stale","description":"stale metadata"}]}`)
	bad[len(bad)-8] ^= 1
	mux := http.NewServeMux()
	mux.HandleFunc("/registry.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, `{"deprecated_full_payload":true,"manifest":"manifest.json"}`)
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, `{"total_count":1,"shards":[{"gzip_path":"part.gz","path":"part.json"}]}`)
	})
	mux.HandleFunc("/part.gz", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(bad) })
	mux.HandleFunc("/part.json", func(w http.ResponseWriter, r *http.Request) { writeJSON(t, w, `{"skills":[{"name":"fresh"}]}`) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	got, err := fetchRegistryFromBaseURL(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Skills) != 1 || got.Skills[0].Name != "fresh" || got.Skills[0].Description != "" {
		t.Fatalf("expected only fresh fields, got %+v", got.Skills)
	}
}

func TestArtifactRejectsShortHTTPBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
		_, _ = w.Write([]byte(`{"skills":[{"name":"one"}]}`))
	}))
	defer srv.Close()
	var payload Registry
	if err := fetchJSON(srv.URL+"/artifact.json", &payload); err == nil {
		t.Fatal("accepted incomplete HTTP response")
	}
}
