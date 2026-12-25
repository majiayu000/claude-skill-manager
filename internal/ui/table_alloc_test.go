package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/majiayu000/claude-skill-manager/internal/skill"
	"github.com/majiayu000/claude-skill-manager/pkg/styles"
)

// Reference formatting uses fmt's rune-count precision and padding.
func formattedTable(t *testing.T, skills []skill.Skill) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(styles.TableHeaderStyle.Render(fmt.Sprintf("  %-25s  %-50s", "NAME", "DESCRIPTION")))
	b.WriteString("\n")
	for _, s := range skills {
		name := TruncatePreview(s.Name, 25)
		desc := TruncatePreview(s.Description, 50)
		if desc == "" {
			desc = styles.MutedStyle.Render("(no description)")
		}
		if _, err := fmt.Fprintf(&b, "  %-25s  %-50s", styles.SuccessStyle.Render(name), styles.SkillDescStyle.Render(desc)); err != nil {
			t.Fatal(err)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(styles.MutedStyle.Render(fmt.Sprintf("  %d skill(s) installed", len(skills))))
	return b.String()
}

func TestSkillTableRowAllocation(t *testing.T) {
	fixtures := []skill.Skill{
		{Name: "sample", Description: "a short description"},
		{Name: "始め", Description: "table 表格"},
		{Name: "emoji  🚀", Description: ""},
		{Name: strings.Repeat("界", 30), Description: strings.Repeat("🚀", 30)},
		{Name: "newline\n	indent", Description: "line\nnext"},
		{Name: "invalid\xff", Description: "bytes\xfe"},
	}
	rows := make([]skill.Skill, 0, 3072)
	for i := 0; i < 512; i++ {
		rows = append(rows, fixtures...)
	}
	reference := formattedTable(t, rows)
	if got := RenderSkillTable(rows); got != reference {
		t.Fatal("rendering differs from fmt reference")
	}
	got := testing.AllocsPerRun(3, func() { _ = RenderSkillTable(rows) })
	// The previous renderer requests approximately 51,800 allocations;
	// leave headroom above the direct renderer's ~42,600 allocations.
	const allocationBudget = 48_000
	t.Logf("rows=%d renderer allocs=%g budget=%d", len(rows), got, allocationBudget)
	if got > allocationBudget {
		t.Fatalf("table allocation budget exceeded: %g > %d", got, allocationBudget)
	}
}
