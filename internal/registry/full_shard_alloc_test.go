package registry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"
)

// This transport exercises the production registry pointer and manifest
// reconstruction without making network requests or using live data.
type shardFixtureTransport map[string][]byte

func (f shardFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := f[r.URL.Path]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header), Request: r}, nil
}

func fullShardFixture(t testing.TB, sizes []int) (Registry, shardFixtureTransport) {
	t.Helper()
	want := Registry{Version: "2", UpdatedAt: "synthetic"}
	f := shardFixtureTransport{}
	m := registryManifest{SchemaVersion: "2", GeneratedAt: "synthetic"}
	put := func(path string, v any) {
		body, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		f[path] = body
	}
	for i, size := range sizes {
		path := fmt.Sprintf("/part-%d.json", i)
		m.Shards = append(m.Shards, artifactPart{Path: path, Count: size})
		payload := registryShard{Count: size, Skills: make([]Skill, size)}
		for j := range payload.Skills {
			s := Skill{
				Name: fmt.Sprintf("skill-%d-%d", i, j), Repo: "owner/repo",
				Path: fmt.Sprintf("/nested/skill-%d/", j), Description: "fixture Σ",
				Category: "testing", Stars: j,
			}
			expected := s
			if j%2 == 0 {
				s.Branch, expected.Branch = "main", "main"
				expected.Install = fmt.Sprintf("owner/repo/nested/skill-%d", j)
			} else {
				s.Branch, expected.Branch = "feature/test", "feature/test"
				expected.Install = fmt.Sprintf("https://github.com/owner/repo/tree/feature%%2Ftest/nested/skill-%d", j)
			}
			if j%5 == 0 {
				s.Install, expected.Install = "owner/alternate", "owner/alternate"
				if s.Branch != "main" {
					expected.Install = "https://github.com/owner/alternate/tree/feature%2Ftest"
				}
			}
			payload.Skills[j] = s
			want.Skills = append(want.Skills, expected)
		}
		put(path, payload)
		m.TotalCount += size
	}
	want.TotalCount = m.TotalCount
	put("/manifest.json", m)
	put("/registry.json", Registry{DeprecatedFullPayload: true, Manifest: "manifest.json"})
	return want, f
}

func useShardFixture(t testing.TB, fixture shardFixtureTransport) {
	t.Helper()
	previous := httpClient
	httpClient = &http.Client{Transport: fixture}
	t.Cleanup(func() { httpClient = previous })
}

func TestRegistryShardAggregationParity(t *testing.T) {
	for _, sizes := range [][]int{nil, {0}, {0, 0}, {0, 1, 0}, {1, 3, 0, 9, 2}, {16, 16, 16}, {50, 1, 0, 500, 7}} {
		t.Run(fmt.Sprint(sizes), func(t *testing.T) {
			want, f := fullShardFixture(t, sizes)
			useShardFixture(t, f)
			got, err := fetchRegistryFromBaseURL("https://fixture.invalid")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, &want) {
				t.Fatalf("registry mismatch: got len=%d want len=%d", len(got.Skills), len(want.Skills))
			}
		})
	}
}

func BenchmarkRegistryShardAggregation(b *testing.B) {
	for _, sizes := range [][]int{{32768}, {2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048, 2048}} {
		b.Run(fmt.Sprintf("shards%d", len(sizes)), func(b *testing.B) {
			want, fixture := fullShardFixture(b, sizes)
			useShardFixture(b, fixture)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				got, err := fetchRegistryFromBaseURL("https://fixture.invalid")
				if err != nil || len(got.Skills) != len(want.Skills) || got.Skills[len(got.Skills)-1].Install != want.Skills[len(want.Skills)-1].Install {
					b.Fatalf("registry mismatch: %v", err)
				}
			}
		})
	}
}
