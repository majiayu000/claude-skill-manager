package registry

import (
	"fmt"
	"strings"
	"testing"
)

func TestEntryRepoRefAllocation(t *testing.T) {
	const count = 256
	entries := make([]SearchIndexEntry, count)
	for i := range entries {
		entries[i] = SearchIndexEntry{Install: fmt.Sprintf("https://github.com/owner/repo%d/nested/skill/SKILL.md", i), Branch: "main"}
	}
	output := make([]Skill, count)
	allocs := testing.AllocsPerRun(20, func() {
		for i, entry := range entries {
			output[i] = entryToSkill(entry)
		}
	})
	for i, s := range output {
		if s.Repo != fmt.Sprintf("owner/repo%d", i) || s.Install != entries[i].Install {
			t.Fatalf("entry %d: %#v", i, s)
		}
	}
	t.Logf("entryToSkill %d entries: %.0f allocations", count, allocs)
	if allocs != 0 {
		t.Fatalf("unnecessary reference allocations: %.0f", allocs)
	}
}

func TestRepoRefSliceSemantics(t *testing.T) {
	for _, ref := range []string{"", " ", "repo", "/", "//", "/a/", "a//b", "a/b/", "a/b/c", "a/b//c", "  你好/世界/skill.md  ", "https://github.com/", "https://github.com/a/b/tree/dev/s", "HTTP://github.com/a/b", "https://github.com//abc/x", "a/"} {
		trimmed := strings.TrimPrefix(strings.TrimSpace(ref), "https://github.com/")
		parts := strings.Split(trimmed, "/")
		want := trimmed
		if len(parts) >= 2 {
			want = parts[0] + "/" + parts[1]
		}
		if got := repoFromInstallRef(ref); got != want {
			t.Errorf("%q: got %q want %q", ref, got, want)
		}
	}
}
