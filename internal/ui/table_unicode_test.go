package ui

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/majiayu000/claude-skill-manager/internal/skill"
)

func TestSkillTablePreservesUTF8(t *testing.T) {
	name := strings.Repeat("界", 12)
	desc := strings.Repeat("🚀", 16)
	got := RenderSkillTable([]skill.Skill{{Name: name, Description: desc}})
	if !utf8.ValidString(got) {
		t.Fatal("table contains invalid UTF-8")
	}
	if !strings.Contains(got, strings.Repeat("界", 7)+"...") || !strings.Contains(got, strings.Repeat("🚀", 11)+"...") {
		t.Fatalf("table lost complete-character prefix: %q", got)
	}
}
