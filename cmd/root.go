package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pgowl",
	Short: "Modern PostgreSQL Log Analyzer",
	Long: `Modern PostgreSQL Log Analyzer

A fast, Go-native replacement for pgBadger with features it never had.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		rootCmd.Help()
	}
}
