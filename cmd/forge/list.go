package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	listState         string
	listLabels        []string
	listLabelMode     string
	listExcludeLabels []string
	listAssignee      string
	listAuthor        string
	listMentioned     string
	listMilestone     string
	listType          string
	listQuery         string
	listSort          string
	listDirection     string
	listSince         string
	listBefore        string
	listLimit         int
	listPage          int

	listAll         bool
	listAllRepos    bool
	listAssignedMe  bool
	listCreatedMe   bool
	listMentionedMe bool
	listJSONL       bool
	listQuiet       bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		var (
			issues []forgejo.Issue
			err    error
		)

		if listLabelMode != "" && listLabelMode != "and" && listLabelMode != "or" {
			return output.Usagef("--label-mode must be \"and\" or \"or\"")
		}

		if listAllRepos {
			if cmd.Flags().Changed("repo") {
				return output.Usagef("--all-repos cannot be used with --repo")
			}
			if listAssignee != "" || listAuthor != "" || listMentioned != "" {
				return output.Usagef("--all-repos supports --assigned-me, --created-me, and --mentioned-me instead of user filters")
			}

			owner := ""
			if cmd.Flags().Changed("owner") {
				owner = cfg.Owner
			}

			input := service.SearchIssuesInput{
				Server:        cfg.Server,
				Token:         cfg.Token,
				Owner:         owner,
				State:         listState,
				Labels:        listLabels,
				LabelMode:     listLabelMode,
				ExcludeLabels: listExcludeLabels,
				Milestone:     listMilestone,
				Type:          listType,
				Since:         listSince,
				Before:        listBefore,
				Assigned:      listAssignedMe,
				Created:       listCreatedMe,
				Mentioned:     listMentionedMe,
				Query:         listQuery,
				Sort:          listSort,
				Direction:     listDirection,
				Limit:         listLimit,
				Page:          listPage,
			}

			var result *service.ListIssuesResult
			if listAll {
				result, err = service.SearchAllIssues(input)
			} else {
				result, err = service.SearchIssues(input)
			}
			if err != nil {
				return output.Wrap(err, "searching issues")
			}
			issues = result.Issues
		} else {
			owner, repo, err := requireRepo(cfg)
			if err != nil {
				return err
			}

			input := service.ListIssuesInput{
				Server:        cfg.Server,
				Token:         cfg.Token,
				Owner:         owner,
				Repo:          repo,
				State:         listState,
				Labels:        listLabels,
				LabelMode:     listLabelMode,
				ExcludeLabels: listExcludeLabels,
				Assignee:      listAssignee,
				Author:        listAuthor,
				Mentioned:     listMentioned,
				Milestone:     listMilestone,
				Type:          listType,
				Query:         listQuery,
				Sort:          listSort,
				Direction:     listDirection,
				Since:         listSince,
				Before:        listBefore,
				Limit:         listLimit,
				Page:          listPage,
			}

			var result *service.ListIssuesResult
			if listAll {
				result, err = service.ListAllIssues(input)
			} else {
				result, err = service.ListIssues(input)
			}
			if err != nil {
				return output.Wrap(err, "listing issues")
			}
			issues = result.Issues
		}

		if listQuiet {
			for _, issue := range issues {
				if issue.Repository != nil && issue.Repository.FullName != "" {
					fmt.Printf("%s#%d\n", issue.Repository.FullName, issue.Number)
				} else {
					fmt.Printf("#%d\n", issue.Number)
				}
			}
			return nil
		}

		if listJSONL {
			if issues == nil {
				issues = []forgejo.Issue{}
			}
			return output.WriteJSONL(os.Stdout, issues)
		}

		if cfg.JSON {
			if issues == nil {
				issues = []forgejo.Issue{}
			}
			return output.WriteJSON(os.Stdout, issues)
		}

		if len(issues) == 0 {
			fmt.Println("No issues found")
			return nil
		}

		printIssueTable(issues, listAllRepos)
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listState, "state", "s", "", "Filter by state (open, closed, all)")
	listCmd.Flags().StringSliceVarP(&listLabels, "label", "l", nil, "Filter by labels (by name)")
	listCmd.Flags().StringVar(&listLabelMode, "label-mode", "", "Combine labels with \"and\" or \"or\"")
	listCmd.Flags().StringSliceVar(&listExcludeLabels, "exclude-label", nil, "Exclude issues with these labels")
	listCmd.Flags().StringVar(&listAssignee, "assignee", "", "Filter by assignee")
	listCmd.Flags().StringVar(&listAuthor, "author", "", "Filter by author")
	listCmd.Flags().StringVar(&listMentioned, "mentioned", "", "Filter by mentioned user")
	listCmd.Flags().StringVarP(&listMilestone, "milestone", "m", "", "Filter by milestone (by name)")
	listCmd.Flags().StringVar(&listType, "type", "", "Filter by type (issues, pulls, all)")
	listCmd.Flags().StringVarP(&listQuery, "query", "q", "", "Search title and body")
	listCmd.Flags().StringVar(&listSort, "sort", "", "Sort by created, updated, comments, due, or a Forgejo sort value")
	listCmd.Flags().StringVar(&listDirection, "direction", "", "Sort direction for created/updated/comments/due (asc, desc)")
	listCmd.Flags().StringVar(&listSince, "since", "", "Only issues updated after this time")
	listCmd.Flags().StringVar(&listBefore, "before", "", "Only issues updated before this time")
	listCmd.Flags().IntVar(&listLimit, "limit", 0, "Maximum number of issues")
	listCmd.Flags().IntVar(&listPage, "page", 0, "Page number")

	listCmd.Flags().BoolVar(&listAll, "all", false, "Fetch all pages")
	listCmd.Flags().BoolVar(&listAllRepos, "all-repos", false, "Search across accessible repositories")
	listCmd.Flags().BoolVar(&listAssignedMe, "assigned-me", false, "Only issues assigned to the current user (--all-repos)")
	listCmd.Flags().BoolVar(&listCreatedMe, "created-me", false, "Only issues created by the current user (--all-repos)")
	listCmd.Flags().BoolVar(&listMentionedMe, "mentioned-me", false, "Only issues mentioning the current user (--all-repos)")
	listCmd.Flags().BoolVar(&listJSONL, "jsonl", false, "Output one JSON object per line")
	listCmd.Flags().BoolVar(&listQuiet, "quiet", false, "Print issue references only")

	issuesCmd.AddCommand(listCmd)
}
