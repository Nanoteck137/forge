package main

import (
	"fmt"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var fixCmd = &cobra.Command{
	Use:   "fix",
	Short: "Fix issues with literal \\n in their body",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		result, err := service.FixIssues(service.FixIssuesInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
		})
		if err != nil {
			return output.Wrap(err, "fixing issues")
		}

		fmt.Printf("Done. Fixed %d issues.\n", result.FixedCount)
		return nil
	},
}

func init() {
	issuesCmd.AddCommand(fixCmd)
}
