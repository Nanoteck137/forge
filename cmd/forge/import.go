package main

import (
	"fmt"
	"io"
	"os"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/frontmatter"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	importUpdate    bool
	importDedupeKey string
	importDryRun    bool
)

var importCmd = &cobra.Command{
	Use:   "import <file>",
	Short: "Create or update an issue from markdown frontmatter",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		if importUpdate && importDedupeKey != "" {
			return output.Usagef("--update and --dedupe-key cannot be used together")
		}

		input, err := readImportFile(args[0])
		if err != nil {
			return err
		}

		doc, err := frontmatter.ParseIssue(input)
		if err != nil {
			return output.Usagef("parsing markdown: %v", err)
		}

		owner, repo, err := resolveImportRepo(cfg, doc)
		if err != nil {
			return err
		}

		if doc.HasState && doc.State != "" && doc.State != "open" && doc.State != "closed" {
			return output.Usagef("state must be open or closed")
		}

		if importDryRun {
			return writeDryRun(cfg, "import issue", map[string]any{
				"repo":        owner + "/" + repo,
				"update":      importUpdate,
				"forge_issue": doc.ForgeIssue,
				"title":       doc.Title,
				"labels":      doc.Labels,
				"milestone":   doc.Milestone,
				"assignees":   doc.Assignees,
				"state":       doc.State,
				"due_date":    doc.DueDate,
				"body":        doc.Body,
			})
		}

		if importUpdate {
			if doc.ForgeIssue <= 0 {
				return output.Usagef("--update requires forge_issue in the frontmatter")
			}

			editInput := service.EditIssueInput{
				Server: cfg.Server,
				Token:  cfg.Token,
				Owner:  owner,
				Repo:   repo,
				Number: doc.ForgeIssue,
			}

			if doc.Title != "" {
				title := doc.Title
				editInput.Title = &title
			}

			body := doc.Body
			editInput.Body = &body

			if doc.HasLabels {
				labels := doc.Labels
				if labels == nil {
					labels = []string{}
				}
				editInput.SetLabels = labels
			}

			if doc.HasAssignees {
				assignees := doc.Assignees
				if assignees == nil {
					assignees = []string{}
				}
				editInput.SetAssignees = assignees
			}

			if doc.HasMilestone {
				if doc.Milestone == "" {
					editInput.ClearMilestone = true
				} else {
					milestone := doc.Milestone
					editInput.Milestone = &milestone
				}
			}

			if doc.HasState && doc.State != "" {
				state := doc.State
				editInput.State = &state
			}

			if doc.HasDueDate {
				if doc.DueDate == "" {
					editInput.ClearDueDate = true
				} else {
					dueDate := doc.DueDate
					editInput.DueDate = &dueDate
				}
			}

			issue, err := service.EditIssue(editInput)
			if err != nil {
				return output.Wrap(err, "updating issue")
			}

			if cfg.JSON {
				return output.WriteJSON(os.Stdout, issue)
			}

			fmt.Printf("✓ Updated issue #%d\n\n%s\n\n%s\n", issue.Number, issue.Title, issue.HTMLURL)
			return nil
		}

		if doc.Title == "" {
			return output.Usagef("title is required in the frontmatter")
		}

		createInput := service.CreateIssueInput{
			Server:    cfg.Server,
			Token:     cfg.Token,
			Owner:     owner,
			Repo:      repo,
			Title:     doc.Title,
			Body:      doc.Body,
			Labels:    doc.Labels,
			Milestone: doc.Milestone,
			Assignees: doc.Assignees,
			DueDate:   doc.DueDate,
		}

		var (
			issue   *forgejo.Issue
			created = true
		)

		if importDedupeKey != "" {
			result, err := service.CreateIssueDeduped(createInput, importDedupeKey)
			if err != nil {
				return output.Wrap(err, "creating issue")
			}
			issue = result.Issue
			created = result.Created
		} else {
			issue, err = service.CreateIssue(createInput)
			if err != nil {
				return output.Wrap(err, "creating issue")
			}
		}

		if created && doc.HasState && doc.State == "closed" {
			state := "closed"
			issue, err = service.EditIssue(service.EditIssueInput{
				Server: cfg.Server,
				Token:  cfg.Token,
				Owner:  owner,
				Repo:   repo,
				Number: issue.Number,
				State:  &state,
			})
			if err != nil {
				return output.Wrap(err, "closing imported issue")
			}
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, issue)
		}

		if !created {
			fmt.Printf("✓ Using existing issue #%d\n\n%s\n\n%s\n", issue.Number, issue.Title, issue.HTMLURL)
			return nil
		}

		fmt.Printf("✓ Created issue #%d\n\n%s\n\n%s\n", issue.Number, issue.Title, issue.HTMLURL)
		return nil
	},
}

func readImportFile(path string) (string, error) {
	if path == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", output.Wrap(err, "reading stdin")
		}
		return string(data), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", output.Wrap(err, "reading import file")
	}
	return string(data), nil
}

func resolveImportRepo(cfg ResolvedConfig, doc *frontmatter.IssueDocument) (string, string, error) {
	if doc.ForgeRepo != "" {
		owner, repo, ok := parseRepoRef(doc.ForgeRepo)
		if !ok {
			return "", "", output.Usagef("invalid forge_repo: %s", doc.ForgeRepo)
		}
		return owner, repo, nil
	}

	return requireRepo(cfg)
}

func init() {
	importCmd.Flags().BoolVar(&importUpdate, "update", false, "Update the issue referenced by forge_issue")
	importCmd.Flags().StringVar(&importDedupeKey, "dedupe-key", "", "Reuse an existing issue with the same key")
	importCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Show the import request without applying it")

	issuesCmd.AddCommand(importCmd)
}
