package ui

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/majiayu000/claude-skill-manager/internal/skill"
	"github.com/muesli/termenv"
)

func TestEmptyDescriptionRenderAllocation(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	rows := make([]skill.Skill, 4096)
	for i := range rows {
		rows[i].Name = fmt.Sprintf("sample-%04d", i)
	}
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		lipgloss.SetColorProfile(profile)
		if got, want := RenderSkillTable(rows), formattedTable(t, rows); got != want {
			t.Fatalf("profile %v differs", profile)
		}
	}
	lipgloss.SetColorProfile(termenv.ANSI256)
	got := testing.AllocsPerRun(3, func() { _ = RenderSkillTable(rows) })
	t.Logf("empty description table allocs=%g", got)
	if got > 150000 {
		t.Fatalf("allocations %g > 150000", got)
	}
}
