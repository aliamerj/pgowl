package cmd

import (
	"fmt"
	"sort"

	"github.com/aliamerj/pgowl/input"
	"github.com/aliamerj/pgowl/parser"
	"github.com/spf13/cobra"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze <log-files..>",
	Short: "Analyze PostgreSQL log files",
	Long: `Analyze PostgreSQL log files and generate terminal-friendly or JSON reports.

Examples:
  pgowl analyze /var/log/postgresql/postgresql-16-main.log
  `,

	RunE: runAnalyze,
}

func init() {

	rootCmd.AddCommand(analyzeCmd)
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()

	counts := map[parser.Kind]int{}
	totalLines := 0

	err := input.Parse(out, args, func(l input.Line) error {
		totalLines++

		kind := parser.ClassifyLine(l.Text)
		counts[kind]++

		return nil
	})
	if err != nil {
		return err
	}

	fmt.Fprintln(out)
	fmt.Fprintf(out, "total lines: %d\n", totalLines)
	fmt.Fprintln(out, "line types:")

	kinds := make([]parser.Kind, 0, len(counts))
	for k := range counts {
		kinds = append(kinds, k)
	}

	sort.Slice(kinds, func(i, j int) bool {
		return counts[kinds[i]] > counts[kinds[j]]
	})

	for _, k := range kinds {
		fmt.Fprintf(out, "  %-14s %d\n", k, counts[k])
	}

	return nil
}
