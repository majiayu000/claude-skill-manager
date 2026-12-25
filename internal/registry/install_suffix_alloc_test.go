package registry

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode"
)

func TestInstallableRefDoesNotLowercaseWholeBasename(t *testing.T) {
	const count = 1024
	skills := make([]Skill, count)
	for i := range skills {
		skills[i] = Skill{Name: fmt.Sprintf("skill%d", i), Install: fmt.Sprintf("owner/repo/UPPER%d_SKILL.MD", i)}
	}
	var got []Skill
	allocs := testing.AllocsPerRun(10, func() { got = dedupeSkills(skills) })
	if !reflect.DeepEqual(got, skills) {
		t.Fatal("dedup changed distinct entries")
	}
	t.Logf("dedup %d mixed-case markdown refs: %.0f allocations", count, allocs)
	if allocs > 32 {
		t.Fatalf("dedup allocates per basename: %.0f", allocs)
	}
}

func TestInstallableSuffixMatchesLowercaseReference(t *testing.T) {
	// Use the previous whole-basename lowercase rule as the compatibility oracle.
	old := func(ref string) bool {
		parts := strings.Split(strings.TrimSpace(ref), "/")
		base := strings.ToLower(parts[len(parts)-1])
		return len(parts) <= 2 || !strings.HasSuffix(base, ".md") || base == "skill.md" || strings.HasSuffix(base, "_skill.md")
	}
	controls := []string{"SKILL.MD", "ſkill.md", "sKill.md", "skİll.md", "x_sKİll.MD", "x_ſkill.md", "custom.MD", "prefixskill.md", "prefix_SKILL.md", "x\xff_SKILL.md", "sk\xffll.md", "x.\xffmd", "", "目录", "foo.Md/", "  x.MD  "}
	// Include all Unicode scalars that lowercase or fold to relevant ASCII
	// letters, without conflating EqualFold with ToLower (e.g. long s).
	const target = "skill.md"
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !strings.ContainsRune(target, unicode.ToLower(r)) && r != 'ſ' {
			continue
		}
		for i, want := range target {
			if unicode.ToLower(r) == want || (r == 'ſ' && want == 's') {
				controls = append(controls, target[:i]+string(r)+target[i+1:])
			}
		}
	}
	for _, base := range controls {
		for _, ref := range []string{base, "owner/" + base, "owner/repo/" + base, "owner/repo/prefix_" + base, "https://github.com/owner/repo/" + base} {
			if got, want := isInstallableSkillRef(ref), old(ref); got != want {
				t.Errorf("ref %q: got %v, want %v", ref, got, want)
			}
		}
	}
}

func TestSearchMixedCaseRefsFromFreshCache(t *testing.T) {
	writeConfigForRegistryTest(t, "http://127.0.0.1:1")
	const count = 1024
	idx := &SearchIndex{Skills: make([]SearchIndexEntry, count+1), TotalCount: count + 1}
	for i := range count {
		idx.Skills[i] = SearchIndexEntry{Name: fmt.Sprintf("keyword%d", i), Install: fmt.Sprintf("owner/repo/UPPER%d_SKILL.MD", i)}
	}
	idx.Skills[count] = SearchIndexEntry{Name: "keyword-command", Install: "owner/repo/COMMAND.MD"}
	if err := saveSearchIndexCache(idx); err != nil {
		t.Fatal(err)
	}
	var got []Skill
	var source RegistrySource
	var err error
	allocs := testing.AllocsPerRun(5, func() { got, source, err = SearchWithSource("keyword") })
	if err != nil || source != RegistrySourceCache || len(got) != count {
		t.Fatalf("got %d, %q, %v", len(got), source, err)
	}
	for i, r := range got {
		if r.Name != idx.Skills[i].Name || r.Install != idx.Skills[i].Install {
			t.Fatalf("index %d: got %+v", i, r)
		}
	}
	t.Logf("public cached search: %.0f allocations for %d matching refs", allocs, count)
}
