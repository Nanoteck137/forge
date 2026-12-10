package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	titleFlag     string
	bodyFlag      string
	bodyFileFlag  string
	editorFlag    bool
	signFlag      bool
	labelFlags    []string
	milestoneFlag string
	assigneeFlags []string
	dueDateFlag   string
	dedupeKeyFlag string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new issue",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		if cmd.Flags().Changed("body") && bodyFileFlag != "" {
			return output.Usagef("--body and --body-file cannot be used together")
		}

		title := titleFlag
		body, err := resolveBody(cmd, title)
		if err != nil {
			return err
		}

		if title == "" {
			return output.Usagef("--title is required (or provide a title via --editor)")
		}

		input := service.CreateIssueInput{
			Server:    cfg.Server,
			Token:     cfg.Token,
			Owner:     owner,
			Repo:      repo,
			Title:     title,
			Body:      body,
			Labels:    labelFlags,
			Milestone: milestoneFlag,
			Assignees: assigneeFlags,
			DueDate:   dueDateFlag,
			Sign:      signFlag,
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "create issue", map[string]any{
				"repo":       owner + "/" + repo,
				"title":      title,
				"body":       body,
				"labels":     labelFlags,
				"milestone":  milestoneFlag,
				"assignees":  assigneeFlags,
				"due_date":   dueDateFlag,
				"sign":       signFlag,
				"dedupe_key": dedupeKeyFlag,
			})
		}

		var (
			issue   *forgejo.Issue
			created = true
		)

		if dedupeKeyFlag != "" {
			result, err := service.CreateIssueDeduped(input, dedupeKeyFlag)
			if err != nil {
				return output.Wrap(err, "creating issue")
			}
			issue = result.Issue
			created = result.Created
		} else {
			issue, err = service.CreateIssue(input)
			if err != nil {
				return output.Wrap(err, "creating issue")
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

func init() {
	createCmd.Flags().StringVarP(&titleFlag, "title", "t", "", "Issue title")
	createCmd.Flags().StringVarP(&bodyFlag, "body", "b", "", "Issue body")
	createCmd.Flags().StringVar(&bodyFileFlag, "body-file", "", "Read issue body from file")
	createCmd.Flags().BoolVar(&editorFlag, "editor", false, "Open editor to write issue")
	createCmd.Flags().BoolVar(&signFlag, "sign", false, "Append the \"Created by forge\" footer")
	createCmd.Flags().StringSliceVarP(&labelFlags, "label", "l", nil, "Labels (by name)")
	createCmd.Flags().StringVarP(&milestoneFlag, "milestone", "m", "", "Milestone (by name)")
	createCmd.Flags().StringSliceVarP(&assigneeFlags, "assignee", "a", nil, "Assignees (by username)")
	createCmd.Flags().StringVar(&dueDateFlag, "due-date", "", "Due date (YYYY-MM-DD)")
	createCmd.Flags().StringVar(&dedupeKeyFlag, "dedupe-key", "", "Reuse an existing issue with the same key")
	createCmd.Flags().Bool("dry-run", false, "Show the create request without applying it")

	issuesCmd.AddCommand(createCmd)
}

func isStdinPiped() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice == 0
}

func readBodyFile(path string) (string, error) {
	if path == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return string(data), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading body file: %w", err)
	}
	return string(data), nil
}

func resolveBody(cmd *cobra.Command, title string) (string, error) {
	switch {
	case cmd.Flags().Changed("body"):
		return bodyFlag, nil

	case bodyFileFlag != "":
		return readBodyFile(bodyFileFlag)

	case isStdinPiped():
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return string(data), nil

	case editorFlag:
		t, body, err := editIssue(title)
		if err != nil {
			return "", err
		}
		titleFlag = t
		return body, nil

	default:
		return "", nil
	}
}

func editIssue(existingTitle string) (title, body string, err error) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	tmpFile, err := os.CreateTemp("", "issue-*.md")
	if err != nil {
		return "", "", fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	var initial string
	if existingTitle != "" {
		initial = "# " + existingTitle + "\n\n"
	} else {
		initial = "# Title\n\n"
	}

	if _, err := tmpFile.WriteString(initial); err != nil {
		tmpFile.Close()
		return "", "", fmt.Errorf("writing template: %w", err)
	}
	tmpFile.Close()

	editorCmd := exec.Command(editor, tmpPath)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr
	if err := editorCmd.Run(); err != nil {
		return "", "", fmt.Errorf("editor exited with error: %w", err)
	}

	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", "", fmt.Errorf("reading edited file: %w", err)
	}

	parsedTitle, parsedBody := parseEditorContent(string(data))
	return parsedTitle, parsedBody, nil
}

func parseEditorContent(content string) (title, body string) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", ""
	}

	lines := strings.SplitN(content, "\n", 2)
	firstLine := strings.TrimSpace(lines[0])

	if strings.HasPrefix(firstLine, "# ") {
		title = strings.TrimSpace(strings.TrimPrefix(firstLine, "# "))
		if len(lines) > 1 {
			body = strings.TrimSpace(lines[1])
		}
	} else {
		body = content
	}
	return
}
