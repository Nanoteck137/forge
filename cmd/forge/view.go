package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var viewComments bool

type issueView struct {
	forgejo.Issue
	CommentCount int               `json:"comment_count"`
	Comments     []forgejo.Comment `json:"comments,omitempty"`
}

var viewCmd = &cobra.Command{
	Use:   "view <issue-ref>",
	Short: "Show details of a specific issue",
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

		issue, err := service.GetIssue(service.GetIssueInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
		})
		if err != nil {
			return output.Wrap(err, "fetching issue")
		}

		var comments []forgejo.Comment
		if viewComments {
			comments, err = service.GetIssueComments(service.GetIssueCommentsInput{
				Server: cfg.Server,
				Token:  cfg.Token,
				Owner:  owner,
				Repo:   repo,
				Number: number,
			})
			if err != nil {
				return output.Wrap(err, "fetching issue comments")
			}
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issueView{
				Issue:        *issue,
				CommentCount: issue.Comments,
				Comments:     comments,
			})
		}

		fmt.Printf("#%d %s\n", issue.Number, issue.Title)
		fmt.Printf("Repository: %s/%s\n", owner, repo)
		fmt.Printf("State: %s\n", issue.State)
		if issue.User.Login != "" {
			fmt.Printf("Author: %s\n", issue.User.Login)
		}

		if len(issue.Labels) > 0 {
			names := make([]string, len(issue.Labels))
			for i, l := range issue.Labels {
				names[i] = l.Name
			}
			fmt.Printf("Labels: %s\n", strings.Join(names, ", "))
		}

		if issue.Milestone != nil {
			fmt.Printf("Milestone: %s\n", issue.Milestone.Title)
		}

		if len(issue.Assignees) > 0 {
			names := make([]string, len(issue.Assignees))
			for i, a := range issue.Assignees {
				names[i] = a.Login
			}
			fmt.Printf("Assignees: %s\n", strings.Join(names, ", "))
		}

		if issue.Created != "" {
			fmt.Printf("Created: %s\n", formatTime(issue.Created))
		}
		if issue.Updated != "" {
			fmt.Printf("Updated: %s\n", formatTime(issue.Updated))
		}

		if issue.Body != "" {
			fmt.Printf("\n%s\n", issue.Body)
		}

		for _, comment := range comments {
			fmt.Printf("\n---\n\n%s (%s)\n\n%s\n", comment.User.Login, formatTime(comment.Created), comment.Body)
		}

		fmt.Printf("\n%s\n", issue.HTMLURL)
		return nil
	},
}

func init() {
	viewCmd.Flags().BoolVar(&viewComments, "comments", false, "Include comments")

	issuesCmd.AddCommand(viewCmd)
}
