package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func broadSearchFixture(rows, distinct int) *SearchIndex {
	idx := &SearchIndex{Skills: make([]SearchIndexEntry, 0, rows+9)}
	for i := range rows {
		id := i % distinct
		name := fmt.Sprintf("Long Name %04d %04d", id, i)
		if i >= distinct {
			name = fmt.Sprintf("Name %04d", id)
		}
		e := SearchIndexEntry{Name: name, Description: "Testing workflows", Category: "tst", Tags: []string{"Testing"}, Stars: i, Install: fmt.Sprintf("owner/repo/skill%d", id)}
		if id%5 == 0 {
			e.Branch = "feature/testing"
		}
		idx.Skills = append(idx.Skills, e)
	}
	idx.Skills = append(idx.Skills,
		SearchIndexEntry{Name: "Testing command", Install: "owner/repo/commands/other.md"},
		SearchIndexEntry{Name: "Testing fallback", Install: "", Description: "first fallback"},
		SearchIndexEntry{Name: "Testing fallback", Install: " ", Description: "tie"},
		SearchIndexEntry{Name: "Testing Other", Install: "owner/repo/SKILL.MD", Branch: "main"},
		SearchIndexEntry{Name: "Tést", Install: "owner/repo/unicode", Tags: []string{"ΣΚΙΛΛ"}},
		SearchIndexEntry{Name: "No match", Install: "owner/repo/unmatched"},
		SearchIndexEntry{Name: "Testing branch", Install: "owner/repo.md", Branch: "dev"},
		SearchIndexEntry{Name: "Testing branch valid", Install: "owner/repo.md", Branch: "main"},
	)
	idx.TotalCount = len(idx.Skills)
	return idx
}

// Preserve the old complete owned result array followed by nonmutating
// deduplication as an oracle, including empty-result and shorter-name ties.
func searchCompactionOracle(idx *SearchIndex, keyword string) []Skill {
	var matches []Skill
	keyword = strings.ToLower(keyword)
	for _, e := range idx.Skills {
		if !isInstallableSkillRef(e.Install) {
			continue
		}
		match := strings.Contains(strings.ToLower(e.Name), keyword) || strings.Contains(strings.ToLower(e.Description), keyword)
		for _, tag := range e.Tags {
			match = match || strings.Contains(strings.ToLower(tag), keyword)
		}
		if match {
			matches = append(matches, entryToSkill(e))
		}
	}
	seen := map[string]int{}
	result := make([]Skill, 0, len(matches))
	for _, s := range matches {
		if !isInstallableSkillRef(s.Install) {
			continue
		}
		key := s.Install
		if key == "" {
			key = s.Name + "|" + s.Repo + "|" + s.Path
		}
		if at, ok := seen[key]; ok {
			if s.Name != "" && (result[at].Name == "" || len(s.Name) < len(result[at].Name)) {
				result[at] = s
			}
			continue
		}
		seen[key] = len(result)
		result = append(result, s)
	}
	return result
}

func TestBroadSearchCompactionParity(t *testing.T) {
	writeConfigForRegistryTest(t, "http://127.0.0.1:1")
	for _, distinct := range []int{1, 128, 512} {
		idx := broadSearchFixture(512, distinct)
		if err := saveSearchIndexCache(idx); err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{"", "TESTING", "Long Name", "name 0001", "ΣΚΙΛΛ", "tést", "not present", "No match"} {
			want := searchCompactionOracle(idx, q)
			got, source, err := SearchWithSource(q)
			if err != nil || source != RegistrySourceCache || !reflect.DeepEqual(got, want) {
				t.Fatalf("distinct %d query %q: got count %d source %q err %v want count %d", distinct, q, len(got), source, err, len(want))
			}
		}
	}
}

func BenchmarkSearchBroadCache(b *testing.B) {
	for _, distinct := range []int{4096, 1024} {
		b.Run(fmt.Sprintf("distinct%d", distinct), func(b *testing.B) {
			home := b.TempDir()
			b.Setenv("HOME", home)
			b.Setenv("XDG_CACHE_HOME", home)
			if err := os.WriteFile(filepath.Join(home, ".skrc"), []byte(`{"registry":"http://127.0.0.1:1"}`), 0600); err != nil {
				b.Fatal(err)
			}
			idx := broadSearchFixture(4096, distinct)
			if err := saveSearchIndexCache(idx); err != nil {
				b.Fatal(err)
			}
			want := searchCompactionOracle(idx, "Testing")
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				got, source, err := SearchWithSource("Testing")
				if err != nil || source != RegistrySourceCache || len(got) != len(want) {
					b.Fatalf("got count %d source %q err %v want count %d", len(got), source, err, len(want))
				}
			}
		})
	}
}
