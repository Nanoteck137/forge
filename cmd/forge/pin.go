package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var pinCmd = &cobra.Command{
	Use:   "pin <issue-ref>",
	Short: "Pin an issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setIssuePinned(cmd, args[0], true)
	},
}

var unpinCmd = &cobra.Command{
	Use:   "unpin <issue-ref>",
	Short: "Unpin an issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setIssuePinned(cmd, args[0], false)
	},
}

func setIssuePinned(cmd *cobra.Command, rawRef string, pinned bool) error {
	cfg := resolveConfig(cmd)

	if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
		return err
	}

	owner, repo, number, err := resolveIssueRef(cfg, rawRef)
	if err != nil {
		return err
	}

	dryRun, _ := cmd.Flags().GetBool("dry-run")
	if dryRun {
		return writeDryRun(cfg, "pin issue", map[string]any{
			"issue":  fmt.Sprintf("%s/%s#%d", owner, repo, number),
			"pinned": pinned,
		})
	}

	issue, err := service.PinIssue(service.PinIssueInput{
		Server: cfg.Server,
		Token:  cfg.Token,
		Owner:  owner,
		Repo:   repo,
		Number: number,
		Pinned: pinned,
	})
	if err != nil {
		return output.Wrap(err, "updating issue pin")
	}

	if cfg.JSON {
		return output.WriteJSON(os.Stdout, issue)
	}

	action := "Pinned"
	if !pinned {
		action = "Unpinned"
	}
	fmt.Printf("✓ %s issue #%d\n", action, issue.Number)
	return nil
}

func init() {
	pinCmd.Flags().Bool("dry-run", false, "Show the pin request without applying it")
	unpinCmd.Flags().Bool("dry-run", false, "Show the unpin request without applying it")

	issuesCmd.AddCommand(pinCmd)
	issuesCmd.AddCommand(unpinCmd)
}
