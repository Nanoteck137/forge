package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var assignCmd = &cobra.Command{
	Use:   "assign <issue-ref> <user>...",
	Short: "Assign users to an issue",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, number, err := resolveIssueRef(cfg, args[0])
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "assign issue", map[string]any{
				"issue": fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"users": args[1:],
			})
		}

		issue, err := service.EditIssue(service.EditIssueInput{
			Server:       cfg.Server,
			Token:        cfg.Token,
			Owner:        owner,
			Repo:         repo,
			Number:       number,
			AddAssignees: args[1:],
		})
		if err != nil {
			return output.Wrap(err, "assigning issue")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		fmt.Printf("✓ Assigned issue #%d to %s\n", issue.Number, joinNames(args[1:]))
		return nil
	},
}

var unassignCmd = &cobra.Command{
	Use:   "unassign <issue-ref> <user>...",
	Short: "Remove assignees from an issue",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, number, err := resolveIssueRef(cfg, args[0])
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "unassign issue", map[string]any{
				"issue": fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"users": args[1:],
			})
		}

		issue, err := service.EditIssue(service.EditIssueInput{
			Server:          cfg.Server,
			Token:           cfg.Token,
			Owner:           owner,
			Repo:            repo,
			Number:          number,
			RemoveAssignees: args[1:],
		})
		if err != nil {
			return output.Wrap(err, "unassigning issue")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		fmt.Printf("✓ Removed %s from issue #%d\n", joinNames(args[1:]), issue.Number)
		return nil
	},
}

func joinNames(names []string) string {
	result := ""
	for i, name := range names {
		if i > 0 {
			result += ", "
		}
		result += name
	}
	return result
}

func init() {
	assignCmd.Flags().Bool("dry-run", false, "Show the assignment request without applying it")
	unassignCmd.Flags().Bool("dry-run", false, "Show the unassignment request without applying it")

	issuesCmd.AddCommand(assignCmd)
	issuesCmd.AddCommand(unassignCmd)
}
