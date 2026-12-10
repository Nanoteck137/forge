package service

import "strings"

func normalizeIssueType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "issue", "issues":
		return "issues"
	case "pull", "pulls", "pr", "prs":
		return "pulls"
	case "all":
		return ""
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeIssueSort(sort, direction string) string {
	sort = strings.ToLower(strings.TrimSpace(sort))
	direction = strings.ToLower(strings.TrimSpace(direction))

	switch sort {
	case "":
		if direction == "asc" {
			return "oldest"
		}
		return ""
	case "latest", "oldest", "recentupdate", "leastupdate", "mostcomment",
		"leastcomment", "nearduedate", "farduedate", "relevance":
		return sort
	case "created":
		if direction == "asc" {
			return "oldest"
		}
		return "latest"
	case "updated":
		if direction == "asc" {
			return "leastupdate"
		}
		return "recentupdate"
	case "comments":
		if direction == "asc" {
			return "leastcomment"
		}
		return "mostcomment"
	case "due", "due_date", "duedate":
		if direction == "asc" {
			return "nearduedate"
		}
		return "farduedate"
	default:
		if direction == "asc" {
			return "oldest"
		}
		return sort
	}
}
