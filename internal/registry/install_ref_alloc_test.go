package registry

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestInstallableRefAllocation(t *testing.T) {
	const count = 256
	skills := make([]Skill, count)
	for i := range skills {
		skills[i] = Skill{Name: fmt.Sprintf("name%d", i), Install: fmt.Sprintf("owner/repo/skill%d", i)}
	}
	var result []Skill
	allocs := testing.AllocsPerRun(20, func() { result = dedupeSkills(skills) })
	if !reflect.DeepEqual(result, skills) {
		t.Fatal("dedup changed distinct entries")
	}
	t.Logf("dedupe %d references: %.0f allocations", count, allocs)
	if allocs > 32 {
		t.Fatalf("dedupe allocates per reference: %.0f", allocs)
	}
}

func TestInstallableRefSemantics(t *testing.T) {
	for _, ref := range []string{"", " ", "repo", "owner/repo", "owner/repo.md", "owner/repo/path.md", "owner/repo/SKILL.MD", "owner/repo/some_SKILL.md", "owner/repo/other.Md", "owner/repo/path", "owner/repo/path.md/", "/repo.md", "//repo.md", "//skill.md", "https://github.com/owner/repo/path.md", "https://github.com/owner/repo/SKILL.md", " owner/repo/path.md ", "owner/repo/你好.md", "owner/repo/KILL.md"} {
		parts := strings.Split(strings.TrimSpace(ref), "/")
		base := strings.ToLower(parts[len(parts)-1])
		want := len(parts) <= 2 || !strings.HasSuffix(base, ".md") || base == "skill.md" || strings.HasSuffix(base, "_skill.md")
		if got := isInstallableSkillRef(ref); got != want {
			t.Errorf("%q: got %v want %v", ref, got, want)
		}
	}
}
