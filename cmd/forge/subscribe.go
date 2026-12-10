package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var subscribeCmd = &cobra.Command{
	Use:   "subscribe <issue-ref>",
	Short: "Subscribe to an issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setIssueSubscribed(cmd, args[0], true)
	},
}

var unsubscribeCmd = &cobra.Command{
	Use:   "unsubscribe <issue-ref>",
	Short: "Unsubscribe from an issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setIssueSubscribed(cmd, args[0], false)
	},
}

func setIssueSubscribed(cmd *cobra.Command, rawRef string, subscribe bool) error {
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
		return writeDryRun(cfg, "subscribe issue", map[string]any{
			"issue":     fmt.Sprintf("%s/%s#%d", owner, repo, number),
			"subscribe": subscribe,
		})
	}

	issue, err := service.SubscribeIssue(service.SubscribeIssueInput{
		Server:    cfg.Server,
		Token:     cfg.Token,
		Owner:     owner,
		Repo:      repo,
		Number:    number,
		Subscribe: subscribe,
	})
	if err != nil {
		return output.Wrap(err, "updating issue subscription")
	}

	if cfg.JSON {
		return output.WriteJSON(os.Stdout, issue)
	}

	action := "Subscribed to"
	if !subscribe {
		action = "Unsubscribed from"
	}
	fmt.Printf("✓ %s issue #%d\n", action, issue.Number)
	return nil
}

func init() {
	subscribeCmd.Flags().Bool("dry-run", false, "Show the subscribe request without applying it")
	unsubscribeCmd.Flags().Bool("dry-run", false, "Show the unsubscribe request without applying it")

	issuesCmd.AddCommand(subscribeCmd)
	issuesCmd.AddCommand(unsubscribeCmd)
}
