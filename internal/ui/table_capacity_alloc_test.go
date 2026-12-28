package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/majiayu000/claude-skill-manager/internal/skill"
	"github.com/muesli/termenv"
)

func largeTableRows() []skill.Skill {
	rows := make([]skill.Skill, 4096)
	for i := range rows {
		rows[i] = skill.Skill{Name: fmt.Sprintf("sample-%04d", i), Description: "a short synthetic description"}
	}
	return rows
}

func BenchmarkLargeSkillTableCapacity(b *testing.B) {
	oldProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	b.Cleanup(func() { lipgloss.SetColorProfile(oldProfile) })
	rows := largeTableRows()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = RenderSkillTable(rows)
	}
}

func TestLargeSkillTableCapacity(t *testing.T) {
	result := testing.Benchmark(BenchmarkLargeSkillTableCapacity)
	// The previous dynamically growing output builder requests about 2.4 MB
	// per render on Go 1.26. Budget ample headroom above ~1.2 MB after reserving
	// the row lower bound (in addition to explicit rendered-output controls).
	const budget = 1_800_000
	t.Logf("large table alloc bytes=%d allocs=%d", result.AllocedBytesPerOp(), result.AllocsPerOp())
	if result.AllocedBytesPerOp() > budget {
		t.Fatalf("large table requests %d bytes, want <= %d", result.AllocedBytesPerOp(), budget)
	}
}

func TestReservedTablePreservesFormatting(t *testing.T) {
	oldProfile := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProfile) })
	rows := []skill.Skill{
		{Name: "sample", Description: "a short description"},
		{Name: "界🚀", Description: ""},
		{Name: strings.Repeat("界", 40), Description: strings.Repeat("🚀", 50)},
		{Name: "tabs\tnewline\n", Description: "invalid\xff"},
	}
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		lipgloss.SetColorProfile(profile)
		for _, count := range []int{1, 4, 4096} {
			repeated := make([]skill.Skill, count)
			for i := range repeated {
				repeated[i] = rows[i%len(rows)]
			}
			if got, want := RenderSkillTable(repeated), formattedTable(t, repeated); got != want {
				t.Fatalf("format changed for profile=%v count=%d", profile, count)
			}
		}
	}
}
