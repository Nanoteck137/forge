package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
)

func toJSON(v any) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(data)
}

func printTable(headers ...string) {
	fmt.Println(strings.Join(headers, "\t"))
}

func printRow(vals ...string) {
	fmt.Println(strings.Join(vals, "\t"))
}

func printIssueTable(issues []forgejo.Issue, showRepo bool) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	if showRepo {
		fmt.Fprintln(writer, "ISSUE\tREPO\tSTATE\tTITLE\tLABELS\tASSIGNEES\tMILESTONE\tUPDATED")
	} else {
		fmt.Fprintln(writer, "ISSUE\tSTATE\tTITLE\tLABELS\tASSIGNEES\tMILESTONE\tUPDATED")
	}

	for _, issue := range issues {
		labels := make([]string, 0, len(issue.Labels))
		for _, label := range issue.Labels {
			labels = append(labels, label.Name)
		}

		assignees := make([]string, 0, len(issue.Assignees))
		for _, assignee := range issue.Assignees {
			assignees = append(assignees, assignee.Login)
		}

		milestone := ""
		if issue.Milestone != nil {
			milestone = issue.Milestone.Title
		}

		ref := fmt.Sprintf("#%d", issue.Number)
		if showRepo {
			repo := ""
			if issue.Repository != nil {
				repo = issue.Repository.FullName
			}
			fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				ref, repo, issue.State, issue.Title,
				strings.Join(labels, ", "), strings.Join(assignees, ", "),
				milestone, formatTime(issue.Updated))
			continue
		}

		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			ref, issue.State, issue.Title,
			strings.Join(labels, ", "), strings.Join(assignees, ", "),
			milestone, formatTime(issue.Updated))
	}

	_ = writer.Flush()
}

func writeDryRun(cfg ResolvedConfig, action string, payload any) error {
	if cfg.JSON {
		return output.WriteJSON(os.Stdout, map[string]any{
			"dry_run": true,
			"action":  action,
			"request": payload,
		})
	}

	fmt.Printf("Dry run: %s\n", action)
	fmt.Println(toJSON(payload))
	return nil
}

func confirmAction(yes bool, prompt string) error {
	if yes {
		return nil
	}

	if jsonFlag || isStdinPiped() {
		return output.Usagef("%s; use --yes in non-interactive mode", prompt)
	}

	fmt.Printf("%s [y/N]: ", prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if answer != "y" && answer != "yes" {
		return output.Usagef("aborted")
	}

	return nil
}

func formatDate(s string) string {
	if s == "" {
		return ""
	}

	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if parsed, err := time.Parse(layout, s); err == nil {
			return parsed.Format("2006-01-02")
		}
	}

	return s
}

func formatTime(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}

	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case d < 24*time.Hour:
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case d < 30*24*time.Hour:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("Jan 2, 2006")
	}
}
