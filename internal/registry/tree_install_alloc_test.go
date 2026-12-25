package registry

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestTreeInstallEntryAllocations(t *testing.T) {
	const count = 256
	entries := make([]SearchIndexEntry, count)
	expected := make([]string, count)
	for i := range entries {
		ref := fmt.Sprintf("owner/repo%d/nested//skill/SKILL.md", i)
		entries[i] = SearchIndexEntry{Install: ref, Branch: "feature/one"}
		expected[i] = fmt.Sprintf("https://github.com/owner/repo%d/tree/feature%%2Fone/nested//skill/SKILL.md", i)
	}
	output := make([]Skill, count)
	allocs := testing.AllocsPerRun(20, func() {
		for i, e := range entries {
			output[i] = entryToSkill(e)
		}
	})
	for i, s := range output {
		if s.Install != expected[i] || s.Repo != fmt.Sprintf("owner/repo%d", i) {
			t.Fatalf("entry %d: %#v", i, s)
		}
	}
	t.Logf("entryToSkill %d non-main nested entries: %.0f allocations", count, allocs)
	if allocs > 2*count {
		t.Fatalf("unnecessary allocations: %.0f", allocs)
	}
}

func TestTreeInstallReferenceParity(t *testing.T) {
	for _, ref := range []string{"", "/", "///", "/repo/", "a/b", "a/b/", "/a/b/c/", "a//b", "a/b//c", "a/b///c", "a/b/你好/世 界", "a/b/%2F/foo", "a/b/?#/", "a/b/.././x"} {
		for _, branch := range []string{"dev", "feature/one", "话题/一", "", "a b?#%"} {
			parts := strings.Split(strings.Trim(ref, "/"), "/")
			want := ref
			if len(parts) >= 2 {
				want = fmt.Sprintf("https://github.com/%s/%s/tree/%s", parts[0], parts[1], url.PathEscape(branch))
				if len(parts) > 2 {
					want += "/" + strings.Join(parts[2:], "/")
				}
			}
			if got := githubTreeInstall(ref, branch); got != want {
				t.Errorf("%q %q: got %q want %q", ref, branch, got, want)
			}
		}
	}
}
