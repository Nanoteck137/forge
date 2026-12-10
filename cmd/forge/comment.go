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
	commentBody     string
	commentBodyFile string
	commentEditor   bool

	commentsLimit int
	commentsPage  int
	commentsJSONL bool
)

var commentCmd = &cobra.Command{
	Use:   "comment <issue-ref>",
	Short: "Add a comment to an issue",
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

		if cmd.Flags().Changed("body") && commentBodyFile != "" {
			return output.Usagef("--body and --body-file cannot be used together")
		}

		body, err := resolveNewCommentBody(cmd)
		if err != nil {
			return err
		}
		if body == "" {
			return output.Usagef("comment body is empty")
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "add comment", map[string]any{
				"issue": fmt.Sprintf("%s/%s#%d", owner, repo, number),
				"body":  body,
			})
		}

		comment, err := service.CreateIssueComment(service.CreateIssueCommentInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
			Body:   body,
		})
		if err != nil {
			return output.Wrap(err, "adding comment")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, comment)
		}

		fmt.Printf("✓ Added comment to issue #%d\n\n%s\n", number, comment.HTMLURL)
		return nil
	},
}

var commentsCmd = &cobra.Command{
	Use:   "comments <issue-ref>",
	Short: "List comments on an issue",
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

		comments, err := service.GetIssueComments(service.GetIssueCommentsInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Number: number,
			Page:   commentsPage,
			Limit:  commentsLimit,
		})
		if err != nil {
			return output.Wrap(err, "listing comments")
		}

		if commentsJSONL {
			if comments == nil {
				comments = []forgejo.Comment{}
			}
			return output.WriteJSONL(os.Stdout, comments)
		}

		if cfg.JSON {
			if comments == nil {
				comments = []forgejo.Comment{}
			}
			return output.WriteJSON(os.Stdout, comments)
		}

		if len(comments) == 0 {
			fmt.Println("No comments found")
			return nil
		}

		for i, comment := range comments {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("#%d %s (%s)\n\n%s\n", comment.ID, comment.User.Login, formatTime(comment.Created), comment.Body)
		}

		return nil
	},
}

func resolveCommentBody(body, file string) (string, error) {
	if file != "" {
		return readBodyFile(file)
	}
	return body, nil
}

func resolveNewCommentBody(cmd *cobra.Command) (string, error) {
	switch {
	case cmd.Flags().Changed("body"):
		return commentBody, nil
	case commentBodyFile != "":
		return readBodyFile(commentBodyFile)
	case isStdinPiped():
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return string(data), nil
	case commentEditor:
		return editComment()
	default:
		return "", nil
	}
}

func editComment() (string, error) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	tmpFile, err := os.CreateTemp("", "comment-*.md")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.WriteString("\n"); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("writing template: %w", err)
	}
	tmpFile.Close()

	editorCmd := exec.Command(editor, tmpPath)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr
	if err := editorCmd.Run(); err != nil {
		return "", fmt.Errorf("editor exited with error: %w", err)
	}

	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", fmt.Errorf("reading edited file: %w", err)
	}

	return strings.TrimSpace(string(data)), nil
}

func init() {
	commentCmd.Flags().StringVarP(&commentBody, "body", "b", "", "Comment body")
	commentCmd.Flags().StringVar(&commentBodyFile, "body-file", "", "Read comment body from a file")
	commentCmd.Flags().BoolVar(&commentEditor, "editor", false, "Open editor to write the comment")
	commentCmd.Flags().Bool("dry-run", false, "Show the comment request without applying it")

	commentsCmd.Flags().IntVar(&commentsLimit, "limit", 0, "Maximum number of comments")
	commentsCmd.Flags().IntVar(&commentsPage, "page", 0, "Page number")
	commentsCmd.Flags().BoolVar(&commentsJSONL, "jsonl", false, "Output one JSON object per line")

	issuesCmd.AddCommand(commentCmd)
	issuesCmd.AddCommand(commentsCmd)
}
