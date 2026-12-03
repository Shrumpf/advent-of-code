package cmd

import (
	"github.com/shrumpf/advent-of-code/cli/internal/tui"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Interactive terminal UI",
	Long: `Open an interactive terminal UI styled after adventofcode.com.

Browse the calendar, read puzzle descriptions, and run every workflow
(download, scaffold, run, test, benchmark, README generation, start/end)
without leaving the terminal. Press ? inside the TUI for all key bindings.

Example:
  cli tui
  cli tui -y 2024 -d 5 -l rust`,
	RunE: func(cmd *cobra.Command, args []string) error {
		year, _ := cmd.Flags().GetInt("year")
		day, _ := cmd.Flags().GetInt("day")
		lang, _ := cmd.Flags().GetString("lang")
		noBg, _ := cmd.Flags().GetBool("no-background")

		return tui.Run(tui.Options{
			Year:            year,
			Day:             day,
			Lang:            lang,
			PaintBackground: !noBg,
		})
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)

	tuiCmd.Flags().IntP("year", "y", 0, "Year to open (default: latest event)")
	tuiCmd.Flags().IntP("day", "d", 0, "Day to select (default: today / latest unlocked)")
	tuiCmd.Flags().StringP("lang", "l", "", "Language to preselect (default: config defaultLanguage)")
	tuiCmd.Flags().Bool("no-background", false, "Don't repaint the terminal background in AoC navy")
}
