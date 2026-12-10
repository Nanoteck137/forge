package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

type dependencyResult struct {
	Issue      *forgejo.Issue `json:"issue"`
	Dependency *forgejo.Issue `json:"dependency"`
}

var dependencyJSONL bool

var dependencyCmd = &cobra.Command{
	Use:   "dependency",
	Short: "Manage issue dependencies",
}

var dependencyAddCmd = &cobra.Command{
	Use:   "add <issue-ref> <dependency-ref>",
	Short: "Make an issue depend on another issue",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, number, err := resolveIssueRef(cfg, args[0])
		if err != nil {
			return err
		}

		dependencyOwner, dependencyRepo, dependencyNumber, err := resolveIssueRef(cfg, args[1])
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "add dependency", map[string]any{
				"issue":      fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"dependency": fmt.Sprintf("%s/%s#%d", dependencyOwner, dependencyRepo, dependencyNumber),
			})
		}

		issue, err := service.AddIssueDependency(service.AddIssueDependencyInput{
			Server:           cfg.Server,
			Token:            cfg.Token,
			Owner:            owner,
			Repo:             repo,
			Number:           number,
			DependencyOwner:  dependencyOwner,
			DependencyRepo:   dependencyRepo,
			DependencyNumber: dependencyNumber,
		})
		if err != nil {
			return output.Wrap(err, "adding dependency")
		}

		dependency, err := service.GetIssue(service.GetIssueInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  dependencyOwner,
			Repo:   dependencyRepo,
			Number: dependencyNumber,
		})
		if err != nil {
			return output.Wrap(err, "fetching dependency")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, dependencyResult{
				Issue:      issue,
				Dependency: dependency,
			})
		}

		fmt.Printf("✓ Issue #%d now depends on %s/%s#%d\n", number, dependencyOwner, dependencyRepo, dependencyNumber)
		return nil
	},
}

var dependencyRemoveCmd = &cobra.Command{
	Use:   "remove <issue-ref> <dependency-ref>",
	Short: "Remove an issue dependency",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, number, err := resolveIssueRef(cfg, args[0])
		if err != nil {
			return err
		}

		dependencyOwner, dependencyRepo, dependencyNumber, err := resolveIssueRef(cfg, args[1])
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "remove dependency", map[string]any{
				"issue":      fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"dependency": fmt.Sprintf("%s/%s#%d", dependencyOwner, dependencyRepo, dependencyNumber),
			})
		}

		issue, err := service.RemoveIssueDependency(service.RemoveIssueDependencyInput{
			Server:           cfg.Server,
			Token:            cfg.Token,
			Owner:            owner,
			Repo:             repo,
			Number:           number,
			DependencyOwner:  dependencyOwner,
			DependencyRepo:   dependencyRepo,
			DependencyNumber: dependencyNumber,
		})
		if err != nil {
			return output.Wrap(err, "removing dependency")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		fmt.Printf("✓ Removed dependency %s/%s#%d from issue #%d\n", dependencyOwner, dependencyRepo, dependencyNumber, number)
		return nil
	},
}

var dependencyListCmd = &cobra.Command{
	Use:   "list <issue-ref>",
	Short: "List issue dependencies",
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

		issues, err := service.ListIssueDependencies(service.ListIssueDependenciesInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
		})
		if err != nil {
			return output.Wrap(err, "listing dependencies")
		}

		if dependencyJSONL {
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
			fmt.Println("No dependencies found")
			return nil
		}

		showRepo := false
		for _, issue := range issues {
			if issue.Repository != nil {
				showRepo = true
				break
			}
		}
		printIssueTable(issues, showRepo)
		return nil
	},
}

func init() {
	dependencyAddCmd.Flags().Bool("dry-run", false, "Show the dependency request without applying it")
	dependencyRemoveCmd.Flags().Bool("dry-run", false, "Show the dependency removal without applying it")
	dependencyListCmd.Flags().BoolVar(&dependencyJSONL, "jsonl", false, "Output one JSON object per line")

	dependencyCmd.AddCommand(dependencyAddCmd)
	dependencyCmd.AddCommand(dependencyRemoveCmd)
	dependencyCmd.AddCommand(dependencyListCmd)

	issuesCmd.AddCommand(dependencyCmd)
}
