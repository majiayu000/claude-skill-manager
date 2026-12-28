package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/majiayu000/claude-skill-manager/internal/skill"
	"github.com/majiayu000/claude-skill-manager/pkg/styles"
)

// RenderSkillTable renders skills as a table.
func RenderSkillTable(skills []skill.Skill) string {
	if len(skills) == 0 {
		return styles.MutedStyle.Render("No skills installed yet.\n\nRun ") +
			styles.CodeStyle.Render("sk install <github-url>") +
			styles.MutedStyle.Render(" to install your first skill.")
	}

	var b strings.Builder
	// Each row has at least 80 bytes: two padded columns, indentation,
	// separator and newline. Reserve that lower bound for the complete
	// table, so the builder need not repeatedly grow for large listings.
	const rowWidth = 2 + 25 + 2 + 50 + 1
	const tableOverhead = 128
	if len(skills) <= (int(^uint(0)>>1)-tableOverhead)/rowWidth {
		b.Grow(tableOverhead + len(skills)*rowWidth)
	}

	header := fmt.Sprintf("  %-25s  %-50s", "NAME", "DESCRIPTION")
	b.WriteString(styles.TableHeaderStyle.Render(header))
	b.WriteString("\n")

	// Empty descriptions share exactly the same styling within a table.
	var emptyDescription string
	for _, s := range skills {
		name := TruncatePreview(s.Name, 25)

		desc := TruncatePreview(s.Description, 50)
		if desc == "" {
			if emptyDescription == "" {
				emptyDescription = styles.SkillDescStyle.Render(styles.MutedStyle.Render("(no description)"))
			}
			desc = emptyDescription
		} else {
			desc = styles.SkillDescStyle.Render(desc)
		}

		b.WriteString("  ")
		writePadded(&b, styles.SuccessStyle.Render(name), 25)
		b.WriteString("  ")
		writePadded(&b, desc, 50)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.MutedStyle.Render(fmt.Sprintf("  %d skill(s) installed", len(skills))))

	return b.String()
}

// writePadded writes the rendered value using the same rune-count width
// as fmt's %-Ns formatting, without constructing a temporary row string.
func writePadded(b *strings.Builder, value string, width int) {
	b.WriteString(value)
	const spaces = "                                                  "
	if padding := width - utf8.RuneCountInString(value); padding > 0 {
		b.WriteString(spaces[:padding])
	}
}

// TruncatePreview retains the existing byte budget while avoiding a cut
// through a multibyte character. Preview limits include the ellipsis.
func TruncatePreview(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	if limit <= 3 {
		return strings.Repeat(".", max(limit, 0))
	}
	end := limit - 3
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end] + "..."
}
