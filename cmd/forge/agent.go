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

var (
	nextAllRepos bool
	nextLabel    string
	nextQuiet    bool

	claimForce    bool
	claimComment  string
	claimBodyFile string
	claimDryRun   bool

	releaseComment  string
	releaseBodyFile string
	releaseDryRun   bool

	contextMarkdown bool
)

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Find the next agent-ready issue",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		input := service.NextIssueInput{
			Server:     cfg.Server,
			Token:      cfg.Token,
			AllRepos:   nextAllRepos,
			ReadyLabel: nextLabel,
		}

		if nextAllRepos {
			if cmd.Flags().Changed("repo") {
				return output.Usagef("--all-repos cannot be used with --repo")
			}
			if cmd.Flags().Changed("owner") {
				input.Owner = cfg.Owner
			}
		} else {
			owner, repo, err := requireRepo(cfg)
			if err != nil {
				return err
			}
			input.Owner = owner
			input.Repo = repo
		}

		issue, err := service.NextIssue(input)
		if err != nil {
			return output.Wrap(err, "finding next issue")
		}

		if issue == nil {
			if cfg.JSON {
				return output.WriteJSON(os.Stdout, nil)
			}
			fmt.Println("No ready issues found")
			return nil
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		if nextQuiet {
			if issue.Repository != nil && issue.Repository.FullName != "" {
				fmt.Printf("%s#%d\n", issue.Repository.FullName, issue.Number)
			} else {
				fmt.Printf("#%d\n", issue.Number)
			}
			return nil
		}

		fmt.Printf("#%d %s\n", issue.Number, issue.Title)
		fmt.Printf("State: %s\n", issue.State)
		if len(issue.Labels) > 0 {
			names := make([]string, 0, len(issue.Labels))
			for _, label := range issue.Labels {
				names = append(names, label.Name)
			}
			fmt.Printf("Labels: %s\n", strings.Join(names, ", "))
		}
		if issue.HTMLURL != "" {
			fmt.Printf("%s\n", issue.HTMLURL)
		}
		return nil
	},
}

type claimOutput struct {
	Issue   *forgejo.Issue `json:"issue"`
	User    string         `json:"user"`
	Claimed bool           `json:"claimed"`
}

var claimCmd = &cobra.Command{
	Use:   "claim <issue-ref>",
	Short: "Claim an issue as the current user",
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

		if cmd.Flags().Changed("comment") && claimBodyFile != "" {
			return output.Usagef("--comment and --body-file cannot be used together")
		}

		comment, err := resolveCommentBody(claimComment, claimBodyFile)
		if err != nil {
			return err
		}

		if claimDryRun {
			return writeDryRun(cfg, "claim issue", map[string]any{
				"issue":   fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"force":   claimForce,
				"comment": comment,
			})
		}

		result, err := service.ClaimIssue(service.ClaimIssueInput{
			Server:  cfg.Server,
			Token:   cfg.Token,
			Owner:   owner,
			Repo:    repo,
			Number:  number,
			Force:   claimForce,
			Comment: comment,
		})
		if err != nil {
			return output.Wrap(err, "claiming issue")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, claimOutput{
				Issue:   result.Issue,
				User:    result.User,
				Claimed: true,
			})
		}

		fmt.Printf("✓ Claimed issue #%d as %s\n", result.Issue.Number, result.User)
		return nil
	},
}

type releaseOutput struct {
	Issue    *forgejo.Issue `json:"issue"`
	User     string         `json:"user"`
	Released bool           `json:"released"`
}

var releaseCmd = &cobra.Command{
	Use:   "release <issue-ref>",
	Short: "Release a claimed issue",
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

		if cmd.Flags().Changed("comment") && releaseBodyFile != "" {
			return output.Usagef("--comment and --body-file cannot be used together")
		}

		comment, err := resolveCommentBody(releaseComment, releaseBodyFile)
		if err != nil {
			return err
		}

		if releaseDryRun {
			return writeDryRun(cfg, "release issue", map[string]any{
				"issue":   fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"comment": comment,
			})
		}

		result, err := service.ReleaseIssue(service.ReleaseIssueInput{
			Server:  cfg.Server,
			Token:   cfg.Token,
			Owner:   owner,
			Repo:    repo,
			Number:  number,
			Comment: comment,
		})
		if err != nil {
			return output.Wrap(err, "releasing issue")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, releaseOutput{
				Issue:    result.Issue,
				User:     result.User,
				Released: true,
			})
		}

		fmt.Printf("✓ Released issue #%d from %s\n", result.Issue.Number, result.User)
		return nil
	},
}

var contextCmd = &cobra.Command{
	Use:   "context <issue-ref>",
	Short: "Show an issue with comments, dependencies, and repository context",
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

		context, err := service.GetIssueContext(service.IssueContextInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
		})
		if err != nil {
			return output.Wrap(err, "getting issue context")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, context)
		}

		printIssueContext(context, contextMarkdown)
		return nil
	},
}

func printIssueContext(context *service.IssueContext, markdown bool) {
	issue := context.Issue

	if markdown {
		fmt.Printf("# #%d %s\n\n", issue.Number, issue.Title)
	} else {
		fmt.Printf("#%d %s\n", issue.Number, issue.Title)
	}

	if context.Repository != nil {
		fmt.Printf("Repository: %s\n", context.Repository.FullName)
	}
	fmt.Printf("State: %s\n", issue.State)
	if issue.User.Login != "" {
		fmt.Printf("Author: %s\n", issue.User.Login)
	}

	if len(issue.Labels) > 0 {
		names := make([]string, 0, len(issue.Labels))
		for _, label := range issue.Labels {
			names = append(names, label.Name)
		}
		fmt.Printf("Labels: %s\n", strings.Join(names, ", "))
	}
	if issue.Milestone != nil {
		fmt.Printf("Milestone: %s\n", issue.Milestone.Title)
	}
	if len(issue.Assignees) > 0 {
		names := make([]string, 0, len(issue.Assignees))
		for _, assignee := range issue.Assignees {
			names = append(names, assignee.Login)
		}
		fmt.Printf("Assignees: %s\n", strings.Join(names, ", "))
	}
	if issue.HTMLURL != "" {
		fmt.Printf("URL: %s\n", issue.HTMLURL)
	}

	if issue.Body != "" {
		fmt.Printf("\n%s\n", issue.Body)
	}

	if len(context.Dependencies) > 0 {
		if markdown {
			fmt.Printf("\n## Dependencies\n\n")
		} else {
			fmt.Printf("\nDependencies:\n")
		}
		for _, dependency := range context.Dependencies {
			fmt.Printf("- #%d %s\n", dependency.Number, dependency.Title)
		}
	}

	if len(context.Comments) > 0 {
		if markdown {
			fmt.Printf("\n## Comments\n")
		} else {
			fmt.Printf("\nComments:\n")
		}
		for _, comment := range context.Comments {
			fmt.Printf("\n### %s (%s)\n\n%s\n", comment.User.Login, formatTime(comment.Created), comment.Body)
		}
	}
}

func init() {
	nextCmd.Flags().BoolVar(&nextAllRepos, "all-repos", false, "Search across accessible repositories")
	nextCmd.Flags().StringVar(&nextLabel, "label", "agent/ready", "Ready label to filter by")
	nextCmd.Flags().BoolVar(&nextQuiet, "quiet", false, "Print the issue reference only")

	claimCmd.Flags().BoolVar(&claimForce, "force", false, "Claim even if another user is assigned")
	claimCmd.Flags().StringVarP(&claimComment, "comment", "c", "", "Add a comment when claiming")
	claimCmd.Flags().StringVar(&claimBodyFile, "body-file", "", "Read the claim comment from a file")
	claimCmd.Flags().BoolVar(&claimDryRun, "dry-run", false, "Show the claim request without applying it")

	releaseCmd.Flags().StringVarP(&releaseComment, "comment", "c", "", "Add a comment when releasing")
	releaseCmd.Flags().StringVar(&releaseBodyFile, "body-file", "", "Read the release comment from a file")
	releaseCmd.Flags().BoolVar(&releaseDryRun, "dry-run", false, "Show the release request without applying it")

	contextCmd.Flags().BoolVar(&contextMarkdown, "markdown", false, "Output as markdown")

	issuesCmd.AddCommand(nextCmd)
	issuesCmd.AddCommand(claimCmd)
	issuesCmd.AddCommand(releaseCmd)
	issuesCmd.AddCommand(contextCmd)
}
