package registry

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestContainsLowerParity(t *testing.T) {
	values := []string{
		"", "ABC", "abc", "MiXeD", "hello WORLD", "Σσς", "Straße", "İKKI", "字Ab",
		"A\xff", "\xffA", "A\x00B", strings.Repeat("A", 255), strings.Repeat("A", 256),
		strings.Repeat("A", 257), strings.Repeat("a", 255) + "K", strings.Repeat("a", 254) + "Σ",
	}
	alphabet := []string{"a", "A", "B", "Σ", "K", "\xff"}
	for _, a := range alphabet {
		for _, b := range alphabet {
			for _, c := range alphabet {
				values = append(values, a+b+c)
			}
		}
	}
	for _, value := range values {
		for _, query := range []string{"", "a", "A", "AB", "b", "Σ", "σ", "ς", "k", "K", "i", "ß", "\xff", "\x00", "界", "aaA", strings.Repeat("A", 256)} {
			lower := strings.ToLower(query)
			want := strings.Contains(strings.ToLower(value), lower)
			if got := containsLower(value, lower); got != want {
				t.Fatalf("value %q keyword %q: got %t, want %t", value, query, got, want)
			}
		}
	}
}

func TestSearchFreshCacheLowerAllocation(t *testing.T) {
	writeConfigForRegistryTest(t, "http://127.0.0.1:1")
	const count = 2048
	idx := &SearchIndex{Skills: make([]SearchIndexEntry, 0, count+8)}
	for i := 0; i < count; i++ {
		idx.Skills = append(idx.Skills, SearchIndexEntry{
			Name:        fmt.Sprintf("Unrelated-%04d", i),
			Description: "Large Collection of Example Skills with Mixed Case",
			Tags:        []string{"Productivity", "Documentation", "Workflows"},
			Install:     fmt.Sprintf("owner/repo%d/skill", i),
		})
	}
	idx.Skills = append(idx.Skills,
		SearchIndexEntry{Name: "TARGET_NAME", Install: "one/repo/skill"},
		SearchIndexEntry{Name: "description", Description: "A TARGET word", Install: "two/repo/skill"},
		SearchIndexEntry{Name: "tag", Tags: []string{"Else", "Target"}, Install: "three/repo/skill"},
		SearchIndexEntry{Name: "duplicate target", Install: "three/repo/skill"},
		SearchIndexEntry{Name: "target", Install: "four/repo/commands/example.md"},
		SearchIndexEntry{Name: "target unicode", Description: "ΣςK", Install: "five/repo/skill"},
	)
	idx.TotalCount = len(idx.Skills)
	if err := saveSearchIndexCache(idx); err != nil {
		t.Fatal(err)
	}
	var got []Skill
	var source RegistrySource
	var err error
	allocs := testing.AllocsPerRun(5, func() {
		got, source, err = SearchWithSource("TaRgEt")
	})
	want := []Skill{entryToSkill(idx.Skills[count]), entryToSkill(idx.Skills[count+1]), entryToSkill(idx.Skills[count+2]), entryToSkill(idx.Skills[count+5])}
	if err != nil || source != RegistrySourceCache || !reflect.DeepEqual(got, want) {
		t.Fatalf("search result: %+v source %q err %v want %+v", got, source, err, want)
	}
	t.Logf("whole SearchWithSource fresh cache, %d nonmatching mixed-case rows: %.0f allocations", count, allocs)
	if allocs > 20000 {
		t.Fatalf("unexpected per-field lowercase allocations: %.0f", allocs)
	}
}
