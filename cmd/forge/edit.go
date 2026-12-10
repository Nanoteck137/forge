package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	editTitle    string
	editBody     string
	editBodyFile string
	editState    string

	editAddLabels    []string
	editRemoveLabels []string
	editSetLabels    []string

	editMilestone      string
	editClearMilestone bool

	editAddAssignees    []string
	editRemoveAssignees []string

	editDueDate      string
	editClearDueDate bool
)

var editCmd = &cobra.Command{
	Use:   "edit <issue-ref>",
	Short: "Edit an issue",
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

		if cmd.Flags().Changed("body") && editBodyFile != "" {
			return output.Usagef("--body and --body-file cannot be used together")
		}
		if cmd.Flags().Changed("milestone") && editClearMilestone {
			return output.Usagef("--milestone and --clear-milestone cannot be used together")
		}
		if cmd.Flags().Changed("due-date") && editClearDueDate {
			return output.Usagef("--due-date and --clear-due-date cannot be used together")
		}
		if cmd.Flags().Changed("set-label") && (cmd.Flags().Changed("add-label") || cmd.Flags().Changed("remove-label")) {
			return output.Usagef("--set-label cannot be used with --add-label or --remove-label")
		}

		input := service.EditIssueInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
		}

		changed := false

		if cmd.Flags().Changed("title") {
			if editTitle == "" {
				return output.Usagef("--title cannot be empty")
			}
			input.Title = &editTitle
			changed = true
		}

		if cmd.Flags().Changed("body") {
			input.Body = &editBody
			changed = true
		}

		if editBodyFile != "" {
			body, err := readBodyFile(editBodyFile)
			if err != nil {
				return err
			}
			input.Body = &body
			changed = true
		}

		if cmd.Flags().Changed("state") {
			if editState != "open" && editState != "closed" {
				return output.Usagef("--state must be open or closed")
			}
			input.State = &editState
			changed = true
		}

		if cmd.Flags().Changed("add-label") {
			input.AddLabels = editAddLabels
			changed = true
		}
		if cmd.Flags().Changed("remove-label") {
			input.RemoveLabels = editRemoveLabels
			changed = true
		}
		if cmd.Flags().Changed("set-label") {
			input.SetLabels = editSetLabels
			changed = true
		}

		if cmd.Flags().Changed("milestone") {
			if editMilestone == "" {
				return output.Usagef("--milestone cannot be empty; use --clear-milestone")
			}
			input.Milestone = &editMilestone
			changed = true
		}
		if editClearMilestone {
			input.ClearMilestone = true
			changed = true
		}

		if cmd.Flags().Changed("add-assignee") {
			input.AddAssignees = editAddAssignees
			changed = true
		}
		if cmd.Flags().Changed("remove-assignee") {
			input.RemoveAssignees = editRemoveAssignees
			changed = true
		}

		if cmd.Flags().Changed("due-date") {
			if editDueDate == "" {
				return output.Usagef("--due-date cannot be empty; use --clear-due-date")
			}
			input.DueDate = &editDueDate
			changed = true
		}
		if editClearDueDate {
			input.ClearDueDate = true
			changed = true
		}

		if !changed {
			return output.Usagef("no changes requested")
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "edit issue", map[string]any{
				"issue":            fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"title":            input.Title,
				"body":             input.Body,
				"state":            input.State,
				"add_labels":       input.AddLabels,
				"remove_labels":    input.RemoveLabels,
				"set_labels":       input.SetLabels,
				"milestone":        input.Milestone,
				"clear_milestone":  input.ClearMilestone,
				"add_assignees":    input.AddAssignees,
				"remove_assignees": input.RemoveAssignees,
				"set_assignees":    input.SetAssignees,
				"due_date":         input.DueDate,
				"clear_due_date":   input.ClearDueDate,
			})
		}

		issue, err := service.EditIssue(input)
		if err != nil {
			return output.Wrap(err, "editing issue")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		fmt.Printf("✓ Updated issue #%d\n\n%s\n\n%s\n", issue.Number, issue.Title, issue.HTMLURL)
		return nil
	},
}

func init() {
	editCmd.Flags().StringVarP(&editTitle, "title", "t", "", "New issue title")
	editCmd.Flags().StringVarP(&editBody, "body", "b", "", "New issue body")
	editCmd.Flags().StringVar(&editBodyFile, "body-file", "", "Read the new issue body from a file")
	editCmd.Flags().StringVarP(&editState, "state", "s", "", "New state (open, closed)")

	editCmd.Flags().StringSliceVar(&editAddLabels, "add-label", nil, "Add labels (repeatable)")
	editCmd.Flags().StringSliceVar(&editRemoveLabels, "remove-label", nil, "Remove labels (repeatable)")
	editCmd.Flags().StringSliceVar(&editSetLabels, "set-label", nil, "Replace all labels (repeatable)")

	editCmd.Flags().StringVarP(&editMilestone, "milestone", "m", "", "Set milestone by title")
	editCmd.Flags().BoolVar(&editClearMilestone, "clear-milestone", false, "Clear the milestone")

	editCmd.Flags().StringSliceVar(&editAddAssignees, "add-assignee", nil, "Add assignees (repeatable)")
	editCmd.Flags().StringSliceVar(&editRemoveAssignees, "remove-assignee", nil, "Remove assignees (repeatable)")

	editCmd.Flags().StringVar(&editDueDate, "due-date", "", "Set due date (YYYY-MM-DD)")
	editCmd.Flags().BoolVar(&editClearDueDate, "clear-due-date", false, "Clear the due date")
	editCmd.Flags().Bool("dry-run", false, "Show the edit request without applying it")

	issuesCmd.AddCommand(editCmd)
}
