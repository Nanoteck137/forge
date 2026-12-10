package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	milestoneListState string

	milestoneCreateTitle       string
	milestoneCreateDescription string
	milestoneCreateDueDate     string

	milestoneEditTitle       string
	milestoneEditDescription string
	milestoneEditDueDate     string
	milestoneEditState       string

	milestoneDeleteYes bool
)

var milestoneCmd = &cobra.Command{
	Use:   "milestone",
	Short: "Manage milestones",
}

var milestoneListCmd = &cobra.Command{
	Use:   "list",
	Short: "List milestones",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		milestones, err := service.ListMilestones(service.ListMilestonesInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			State:  milestoneListState,
		})
		if err != nil {
			return output.Wrap(err, "listing milestones")
		}

		if cfg.JSON {
			if milestones == nil {
				milestones = []forgejo.Milestone{}
			}
			return output.WriteJSON(os.Stdout, milestones)
		}

		if len(milestones) == 0 {
			fmt.Println("No milestones found")
			return nil
		}

		writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(writer, "TITLE\tSTATE\tDUE\tOPEN\tCLOSED\tDESCRIPTION")
		for _, milestone := range milestones {
			fmt.Fprintf(writer, "%s\t%s\t%s\t%d\t%d\t%s\n",
				milestone.Title, milestone.State, formatDate(milestone.DueDate),
				milestone.OpenIssues, milestone.ClosedIssues, milestone.Description)
		}
		_ = writer.Flush()

		return nil
	},
}

var milestoneViewCmd = &cobra.Command{
	Use:   "view <title>",
	Short: "View a milestone",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		milestone, err := service.GetMilestone(service.GetMilestoneInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Title:  args[0],
		})
		if err != nil {
			return output.Wrap(err, "getting milestone")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, milestone)
		}

		fmt.Printf("%s\n", milestone.Title)
		fmt.Printf("State:       %s\n", milestone.State)
		fmt.Printf("Due date:    %s\n", formatDate(milestone.DueDate))
		fmt.Printf("Open:        %d\n", milestone.OpenIssues)
		fmt.Printf("Closed:      %d\n", milestone.ClosedIssues)
		if milestone.Description != "" {
			fmt.Printf("\n%s\n", milestone.Description)
		}

		return nil
	},
}

var milestoneCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a milestone",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "create milestone", map[string]any{
				"repo":        owner + "/" + repo,
				"title":       milestoneCreateTitle,
				"description": milestoneCreateDescription,
				"due_date":    milestoneCreateDueDate,
			})
		}

		milestone, err := service.CreateMilestone(service.CreateMilestoneInput{
			Server:      cfg.Server,
			Token:       cfg.Token,
			Owner:       owner,
			Repo:        repo,
			Title:       milestoneCreateTitle,
			Description: milestoneCreateDescription,
			DueDate:     milestoneCreateDueDate,
		})
		if err != nil {
			return output.Wrap(err, "creating milestone")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, milestone)
		}

		fmt.Printf("✓ Created milestone %s\n", milestone.Title)
		return nil
	},
}

var milestoneEditCmd = &cobra.Command{
	Use:   "edit <title>",
	Short: "Edit a milestone",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		var title *string
		if cmd.Flags().Changed("title") {
			if milestoneEditTitle == "" {
				return output.Usagef("--title cannot be empty")
			}
			title = &milestoneEditTitle
		}

		var description *string
		if cmd.Flags().Changed("description") {
			description = &milestoneEditDescription
		}

		var dueDate *string
		if cmd.Flags().Changed("due-date") {
			dueDate = &milestoneEditDueDate
		}

		var state *string
		if cmd.Flags().Changed("state") {
			if milestoneEditState != "open" && milestoneEditState != "closed" {
				return output.Usagef("--state must be open or closed")
			}
			state = &milestoneEditState
		}

		if title == nil && description == nil && dueDate == nil && state == nil {
			return output.Usagef("no changes requested")
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "edit milestone", map[string]any{
				"repo":        owner + "/" + repo,
				"title":       args[0],
				"new_title":   title,
				"description": description,
				"due_date":    dueDate,
				"state":       state,
			})
		}

		milestone, err := service.EditMilestone(service.EditMilestoneInput{
			Server:      cfg.Server,
			Token:       cfg.Token,
			Owner:       owner,
			Repo:        repo,
			Title:       args[0],
			NewTitle:    title,
			Description: description,
			DueDate:     dueDate,
			State:       state,
		})
		if err != nil {
			return output.Wrap(err, "editing milestone")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, milestone)
		}

		fmt.Printf("✓ Updated milestone %s\n", milestone.Title)
		return nil
	},
}

var milestoneCloseCmd = &cobra.Command{
	Use:   "close <title>",
	Short: "Close a milestone",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "close milestone", map[string]any{
				"repo":  owner + "/" + repo,
				"title": args[0],
			})
		}

		state := "closed"
		milestone, err := service.EditMilestone(service.EditMilestoneInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Title:  args[0],
			State:  &state,
		})
		if err != nil {
			return output.Wrap(err, "closing milestone")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, milestone)
		}

		fmt.Printf("✓ Closed milestone %s\n", milestone.Title)
		return nil
	},
}

var milestoneDeleteCmd = &cobra.Command{
	Use:   "delete <title>",
	Short: "Delete a milestone",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "delete milestone", map[string]any{
				"repo":  owner + "/" + repo,
				"title": args[0],
			})
		}

		if err := confirmAction(milestoneDeleteYes, fmt.Sprintf("Delete milestone %q?", args[0])); err != nil {
			return err
		}

		if err := service.DeleteMilestone(service.DeleteMilestoneInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Title:  args[0],
		}); err != nil {
			return output.Wrap(err, "deleting milestone")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, map[string]any{
				"deleted": true,
				"title":   args[0],
			})
		}

		fmt.Printf("✓ Deleted milestone %s\n", args[0])
		return nil
	},
}

func init() {
	milestoneListCmd.Flags().StringVarP(&milestoneListState, "state", "s", "open", "Filter by state (open, closed, all)")

	milestoneCreateCmd.Flags().StringVarP(&milestoneCreateTitle, "title", "t", "", "Milestone title")
	milestoneCreateCmd.Flags().StringVarP(&milestoneCreateDescription, "description", "d", "", "Milestone description")
	milestoneCreateCmd.Flags().StringVar(&milestoneCreateDueDate, "due-date", "", "Due date (YYYY-MM-DD)")
	milestoneCreateCmd.Flags().Bool("dry-run", false, "Show the create request without applying it")

	milestoneEditCmd.Flags().StringVarP(&milestoneEditTitle, "title", "t", "", "New milestone title")
	milestoneEditCmd.Flags().StringVarP(&milestoneEditDescription, "description", "d", "", "New milestone description")
	milestoneEditCmd.Flags().StringVar(&milestoneEditDueDate, "due-date", "", "New due date (YYYY-MM-DD)")
	milestoneEditCmd.Flags().StringVarP(&milestoneEditState, "state", "s", "", "New state (open, closed)")
	milestoneEditCmd.Flags().Bool("dry-run", false, "Show the edit request without applying it")

	milestoneCloseCmd.Flags().Bool("dry-run", false, "Show the close request without applying it")
	milestoneDeleteCmd.Flags().BoolVarP(&milestoneDeleteYes, "yes", "y", false, "Skip confirmation")
	milestoneDeleteCmd.Flags().Bool("dry-run", false, "Show the delete request without applying it")

	milestoneCmd.AddCommand(milestoneListCmd)
	milestoneCmd.AddCommand(milestoneViewCmd)
	milestoneCmd.AddCommand(milestoneCreateCmd)
	milestoneCmd.AddCommand(milestoneEditCmd)
	milestoneCmd.AddCommand(milestoneCloseCmd)
	milestoneCmd.AddCommand(milestoneDeleteCmd)

	rootCmd.AddCommand(milestoneCmd)
}
