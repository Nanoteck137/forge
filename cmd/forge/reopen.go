package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	reopenComment  string
	reopenBodyFile string
)

var reopenCmd = &cobra.Command{
	Use:   "reopen <issue-ref>",
	Short: "Reopen a closed issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, number, err := resolveIssueRef(cfg, args[0])
		if err != nil {
			return err
		}

		if cmd.Flags().Changed("comment") && reopenBodyFile != "" {
			return output.Usagef("--comment and --body-file cannot be used together")
		}

		comment := ""
		if cmd.Flags().Changed("comment") || reopenBodyFile != "" {
			comment, err = resolveCommentBody(reopenComment, reopenBodyFile)
			if err != nil {
				return err
			}
			if comment == "" {
				return output.Usagef("comment body is empty")
			}
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "reopen issue", map[string]any{
				"issue":   fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"comment": comment,
			})
		}

		state := "open"
		issue, err := service.EditIssue(service.EditIssueInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
			State:  &state,
		})
		if err != nil {
			return output.Wrap(err, "reopening issue")
		}

		if comment != "" {
			if _, err := service.CreateIssueComment(service.CreateIssueCommentInput{
				Server: cfg.Server,
				Token:  cfg.Token,
				Owner:  owner,
				Repo:   repo,
				Number: number,
				Body:   comment,
			}); err != nil {
				return output.Wrap(err, "adding comment")
			}
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		fmt.Printf("✓ Reopened issue #%d\n\n%s\n\n%s\n", issue.Number, issue.Title, issue.HTMLURL)
		return nil
	},
}

func init() {
	reopenCmd.Flags().StringVarP(&reopenComment, "comment", "c", "", "Add a comment when reopening")
	reopenCmd.Flags().StringVar(&reopenBodyFile, "body-file", "", "Read the comment body from a file")
	reopenCmd.Flags().Bool("dry-run", false, "Show the reopen request without applying it")

	issuesCmd.AddCommand(reopenCmd)
}
