package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/frontmatter"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	exportComments bool
	exportOutput   string
)

var exportCmd = &cobra.Command{
	Use:   "export <issue-ref>",
	Short: "Export an issue as markdown with frontmatter",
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

		body := issue.Body
		if exportComments {
			comments, err := service.GetAllIssueComments(service.GetIssueCommentsInput{
				Server: cfg.Server,
				Token:  cfg.Token,
				Owner:  owner,
				Repo:   repo,
				Number: number,
			})
			if err != nil {
				return output.Wrap(err, "fetching comments")
			}

			if len(comments) > 0 {
				var builder strings.Builder
				builder.WriteString(body)
				builder.WriteString("\n\n## Comments\n")
				for _, comment := range comments {
					fmt.Fprintf(&builder, "\n### %s (%s)\n\n%s\n", comment.User.Login, formatTime(comment.Created), comment.Body)
				}
				body = builder.String()
			}
		}

		doc := &frontmatter.IssueDocument{
			Title:        issue.Title,
			Labels:       labelNames(issue.Labels),
			Milestone:    milestoneTitle(issue),
			Assignees:    assigneeNames(issue.Assignees),
			State:        issue.State,
			DueDate:      issue.DueDate,
			ForgeRepo:    owner + "/" + repo,
			ForgeIssue:   issue.Number,
			Body:         body,
			HasLabels:    true,
			HasMilestone: true,
			HasAssignees: true,
			HasState:     true,
			HasDueDate:   true,
		}

		rendered := frontmatter.RenderIssue(doc)
		if exportOutput != "" {
			if err := os.WriteFile(exportOutput, []byte(rendered), 0644); err != nil {
				return output.Wrap(err, "writing export")
			}
			return nil
		}

		fmt.Print(rendered)
		return nil
	},
}

func labelNames(labels []forgejo.Label) []string {
	names := make([]string, 0, len(labels))
	for _, label := range labels {
		names = append(names, label.Name)
	}
	return names
}

func assigneeNames(users []forgejo.User) []string {
	names := make([]string, 0, len(users))
	for _, user := range users {
		names = append(names, user.Login)
	}
	return names
}

func milestoneTitle(issue *forgejo.Issue) string {
	if issue.Milestone == nil {
		return ""
	}
	return issue.Milestone.Title
}

func init() {
	exportCmd.Flags().BoolVar(&exportComments, "comments", false, "Include comments")
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "Write to a file instead of stdout")

	issuesCmd.AddCommand(exportCmd)
}
