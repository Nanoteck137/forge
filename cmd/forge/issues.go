package main

import (
	"github.com/spf13/cobra"
)

var issuesCmd = &cobra.Command{
	Use:     "issue",
	Aliases: []string{"issues", "i"},
	Short:   "Manage issues",
}

func init() {
	rootCmd.AddCommand(issuesCmd)
}
