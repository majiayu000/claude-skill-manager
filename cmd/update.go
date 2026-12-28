package cmd

import (
	"fmt"

	"github.com/majiayu000/claude-skill-manager/internal/skill"
	"github.com/majiayu000/claude-skill-manager/pkg/styles"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:     "update [skill-name]",
	Aliases: []string{"up", "upgrade"},
	Short:   "Show guidance for retired sk installations",
	Long:    "Automatic updates are unavailable. Back up installed skills before switching tools.",
	RunE: func(cmd *cobra.Command, args []string) error {
		skills, err := skill.List()
		if err != nil {
			return fmt.Errorf("failed to list skills: %w", err)
		}

		if len(skills) == 0 {
			fmt.Println(styles.RenderWarning("No skills installed."))
			return nil
		}

		target := ""
		if len(args) > 0 {
			target = args[0]
		}

		if target != "" {
			found := false
			for _, s := range skills {
				if s.Name == target {
					found = true
					break
				}
			}
			if !found {
				fmt.Println(styles.RenderError(fmt.Sprintf("Skill '%s' is not installed.", target)))
				return nil
			}
		}

		fmt.Println(styles.TitleStyle.Render("Automatic updates are unavailable."))
		fmt.Println("Keep your existing files. Back up the skills directory before switching tools.")
		fmt.Println("https://github.com/majiayu000/claude-skill-manager/blob/main/docs/migration.md")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
