package registry

import (
	"fmt"
	"testing"
)

func TestResolveInstallSkipsUnmatchedReferenceNormalization(t *testing.T) {
	const count = 2048
	idx := &SearchIndex{Skills: make([]SearchIndexEntry, count)}
	for i := range idx.Skills {
		idx.Skills[i] = SearchIndexEntry{
			Name:    fmt.Sprintf("unmatched-%d", i),
			Install: fmt.Sprintf("owner/repo%d/nested/skill/SKILL.md", i),
			Branch:  "feature/one",
		}
	}
	idx.Skills = append(idx.Skills,
		SearchIndexEntry{Name: "TARGET", Install: "owner/repo/commands/example.md", Branch: "feature/one"},
		SearchIndexEntry{Name: "target", Install: "owner/repo/nested/skill/SKILL.md", Branch: "feature/one"},
		SearchIndexEntry{Name: "target", Install: "other/repo", Branch: "main"},
	)
	idx.TotalCount = len(idx.Skills)
	var got string
	var err error
	allocs := testing.AllocsPerRun(10, func() {
		got, err = resolveInstallFromIndex(idx, "Target")
	})
	const want = "https://github.com/owner/repo/tree/feature%2Fone/nested/skill/SKILL.md"
	if err != nil || got != want {
		t.Fatalf("got (%q, %v), want %q", got, err, want)
	}
	t.Logf("resolveInstallFromIndex with %d unmatched references: %.0f allocations", count, allocs)
	// URL and basename normalization allocations should belong to the two matching names,
	// including the earlier command markdown ref that is rejected.
	if allocs > 6 {
		t.Fatalf("normalized unmatched references: %.0f allocations", allocs)
	}
}

func TestResolveInstallNameFirstPreservesSelection(t *testing.T) {
	idx := &SearchIndex{Skills: []SearchIndexEntry{
		{Name: "Unrelated", Install: "owner/repo/unrelated/SKILL.md", Branch: "feature/one"},
		{Name: "Σ", Install: "owner/repo/commands/tool.md", Branch: "dev"},
		{Name: "ς", Install: "  owner/repo/nested/SKILL.md  ", Branch: "feature/one"},
		{Name: "σ", Install: "other/repo", Branch: "main"},
		{Name: "blank", Install: "  ", Branch: "dev"},
		{Name: "absolute", Install: "https://github.com/owner/repo/tree/rev/nested", Branch: "dev"},
		{Name: "command-only", Install: "other/repo/commands/tool.md", Branch: "main"},
	}}
	cases := []struct {
		name, want string
		missing    bool
	}{
		{"σ", "https://github.com/owner/repo/tree/feature%2Fone/nested/SKILL.md", false},
		{"BLANK", "", false},
		{"absolute", "https://github.com/owner/repo/tree/rev/nested", false},
		{"command-only", "", true},
		{"missing", "", true},
	}
	for _, tc := range cases {
		got, err := resolveInstallFromIndex(idx, tc.name)
		if got != tc.want || (err != nil) != tc.missing {
			t.Errorf("%q: got (%q,%v), want (%q, missing=%v)", tc.name, got, err, tc.want, tc.missing)
		}
		if tc.missing && (err == nil || err.Error() != fmt.Sprintf("no skill named %q in registry", tc.name)) {
			t.Errorf("%q: unexpected error: %v", tc.name, err)
		}
	}
}

func TestResolveInstallFromFreshCache(t *testing.T) {
	// An isolated fresh cache exercises the public lookup without contacting a registry.
	writeConfigForRegistryTest(t, "http://127.0.0.1:1")
	const count = 2048
	idx := &SearchIndex{Skills: make([]SearchIndexEntry, count)}
	for i := range idx.Skills {
		idx.Skills[i] = SearchIndexEntry{
			Name:    fmt.Sprintf("unmatched-%d", i),
			Install: fmt.Sprintf("owner/repo%d/nested/skill/SKILL.md", i),
			Branch:  "feature/one",
		}
	}
	idx.Skills = append(idx.Skills, SearchIndexEntry{Name: "target", Install: "owner/repo/skill", Branch: "feature/one"})
	idx.TotalCount = len(idx.Skills)
	if err := saveSearchIndexCache(idx); err != nil {
		t.Fatal(err)
	}
	var got string
	var source RegistrySource
	var err error
	allocs := testing.AllocsPerRun(5, func() {
		got, source, err = ResolveInstall("TARGET")
	})
	if err != nil || source != RegistrySourceCache || got != "https://github.com/owner/repo/tree/feature%2Fone/skill" {
		t.Fatalf("got (%q, %q, %v)", got, source, err)
	}
	t.Logf("public ResolveInstall from fresh cache with %d unmatched references: %.0f allocations", count, allocs)
}
