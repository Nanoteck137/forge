package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	listState         string
	listLabels        []string
	listExcludeLabels []string
	listAssignee      string
	listMilestone     string
	listType          string
	listQuery         string
	listSort          string
	listDirection     string
	listLimit         int
	listPage          int
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		result, err := service.ListIssues(service.ListIssuesInput{
			Server:        cfg.Server,
			Token:         cfg.Token,
			Owner:         owner,
			Repo:          repo,
			State:         listState,
			Labels:        listLabels,
			ExcludeLabels: listExcludeLabels,
			Assignee:      listAssignee,
			Milestone:     listMilestone,
			Type:          listType,
			Query:         listQuery,
			Sort:          listSort,
			Direction:     listDirection,
			Limit:         listLimit,
			Page:          listPage,
		})
		if err != nil {
			return output.Wrap(err, "listing issues")
		}

		issuesList := result.Issues

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issuesList)
		}

		if len(issuesList) == 0 {
			fmt.Println("No issues found")
			return nil
		}

		for _, issue := range issuesList {
			labels := ""
			for i, l := range issue.Labels {
				if i > 0 {
					labels += ", "
				}
				labels += l.Name
			}
			if labels != "" {
				labels = "  [" + labels + "]"
			}
			fmt.Printf("#%-5d %-50s %s%s\n", issue.Number, issue.Title, issue.State, labels)
		}

		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listState, "state", "s", "", "Filter by state (open, closed, all)")
	listCmd.Flags().StringSliceVarP(&listLabels, "label", "l", nil, "Filter by labels (by name)")
	listCmd.Flags().StringSliceVar(&listExcludeLabels, "exclude-label", nil, "Exclude issues with these labels")
	listCmd.Flags().StringVar(&listAssignee, "assignee", "", "Filter by assignee")
	listCmd.Flags().StringVarP(&listMilestone, "milestone", "m", "", "Filter by milestone (by name)")
	listCmd.Flags().StringVar(&listType, "type", "", "Filter by type (issues, pulls, all)")
	listCmd.Flags().StringVarP(&listQuery, "query", "q", "", "Search title and body")
	listCmd.Flags().StringVar(&listSort, "sort", "", "Sort by created, updated, comments, or due")
	listCmd.Flags().StringVar(&listDirection, "direction", "", "Sort direction (asc, desc)")
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Maximum number of issues")
	listCmd.Flags().IntVar(&listPage, "page", 0, "Page number")

	issuesCmd.AddCommand(listCmd)
}
