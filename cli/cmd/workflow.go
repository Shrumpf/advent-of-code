package cmd

import (
	"github.com/shrumpf/advent-of-code/cli/internal/config"
	"github.com/shrumpf/advent-of-code/cli/internal/workflow"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start working on a new day",
	Long: `Start working on a new day by downloading input, markdown, and generating templates.

This command combines:
  - download input
  - download markdown
  - generate templates (for specified language)

Example:
  cli start -d 1 -y 2024 -l js`,
	RunE: func(cmd *cobra.Command, args []string) error {
		year, _ := cmd.Flags().GetInt("year")
		day, _ := cmd.Flags().GetInt("day")
		lang, _ := cmd.Flags().GetString("lang")

		workflow.Start(year, day, lang, workflow.Options{})
		return nil
	},
}

var endCmd = &cobra.Command{
	Use:   "end",
	Short: "Finish working on a day",
	Long: `Finish working on a day by updating markdown, running benchmarks, and generating docs.

This command combines:
  - download markdown (to get part 2 if solved)
  - run benchmarks for all languages
  - generate BENCHMARKS.md
  - generate README.md

Example:
  cli end -d 1 -y 2024`,
	RunE: func(cmd *cobra.Command, args []string) error {
		year, _ := cmd.Flags().GetInt("year")
		day, _ := cmd.Flags().GetInt("day")

		workflow.End(year, day)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(endCmd)

	// Start command flags
	startCmd.Flags().IntP("year", "y", config.DefaultYear(), "Year of the puzzle")
	startCmd.Flags().IntP("day", "d", config.DefaultDay(), "Day of the puzzle")
	startCmd.Flags().StringP("lang", "l", config.Get().DefaultLanguage, "Language to generate templates for")

	// End command flags
	endCmd.Flags().IntP("year", "y", config.DefaultYear(), "Year of the puzzle")
	endCmd.Flags().IntP("day", "d", config.DefaultDay(), "Day of the puzzle")
}
