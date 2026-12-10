package frontmatter

import (
	"fmt"
	"strconv"
	"strings"
)

type IssueDocument struct {
	Title      string
	Labels     []string
	Milestone  string
	Assignees  []string
	State      string
	DueDate    string
	ForgeRepo  string
	ForgeIssue int
	Body       string

	HasLabels    bool
	HasMilestone bool
	HasAssignees bool
	HasState     bool
	HasDueDate   bool
}

func ParseIssue(input string) (*IssueDocument, error) {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.TrimPrefix(input, "\ufeff")

	if !strings.HasPrefix(input, "---\n") {
		return &IssueDocument{Body: input}, nil
	}

	rest := input[len("---\n"):]
	closeIndex := strings.Index(rest, "\n---")
	if closeIndex < 0 {
		return nil, fmt.Errorf("unterminated frontmatter")
	}

	header := rest[:closeIndex]
	body := rest[closeIndex+len("\n---"):]
	body = strings.TrimPrefix(body, "\n")

	doc := &IssueDocument{}
	var listKey string

	for _, line := range strings.Split(header, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "- ") {
			value := unquote(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
			switch listKey {
			case "labels":
				doc.Labels = append(doc.Labels, value)
			case "assignees":
				doc.Assignees = append(doc.Assignees, value)
			default:
				return nil, fmt.Errorf("list item without a list key: %q", line)
			}
			continue
		}

		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("invalid frontmatter line: %q", line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		listKey = ""

		switch key {
		case "title":
			doc.Title = unquote(value)
		case "labels":
			doc.HasLabels = true
			doc.Labels, listKey = parseListValue(value, "labels")
		case "assignees":
			doc.HasAssignees = true
			doc.Assignees, listKey = parseListValue(value, "assignees")
		case "milestone":
			doc.HasMilestone = true
			doc.Milestone = unquote(value)
		case "state":
			doc.HasState = true
			doc.State = unquote(value)
		case "due_date":
			doc.HasDueDate = true
			doc.DueDate = unquote(value)
		case "forge_repo":
			doc.ForgeRepo = unquote(value)
		case "forge_issue":
			if value == "" {
				continue
			}
			number, err := strconv.Atoi(unquote(value))
			if err != nil {
				return nil, fmt.Errorf("invalid forge_issue: %q", value)
			}
			doc.ForgeIssue = number
		}
	}

	doc.Body = strings.TrimLeft(body, "\n")
	return doc, nil
}

func RenderIssue(doc *IssueDocument) string {
	var builder strings.Builder

	builder.WriteString("---\n")
	if doc.Title != "" {
		fmt.Fprintf(&builder, "title: %s\n", doc.Title)
	}

	if len(doc.Labels) > 0 || doc.HasLabels {
		writeList(&builder, "labels", doc.Labels)
	}
	if doc.Milestone != "" || doc.HasMilestone {
		fmt.Fprintf(&builder, "milestone: %s\n", doc.Milestone)
	}
	if len(doc.Assignees) > 0 || doc.HasAssignees {
		writeList(&builder, "assignees", doc.Assignees)
	}
	if doc.State != "" || doc.HasState {
		fmt.Fprintf(&builder, "state: %s\n", doc.State)
	}
	if doc.DueDate != "" || doc.HasDueDate {
		fmt.Fprintf(&builder, "due_date: %s\n", doc.DueDate)
	}
	if doc.ForgeRepo != "" {
		fmt.Fprintf(&builder, "forge_repo: %s\n", doc.ForgeRepo)
	}
	if doc.ForgeIssue > 0 {
		fmt.Fprintf(&builder, "forge_issue: %d\n", doc.ForgeIssue)
	}
	builder.WriteString("---\n\n")
	builder.WriteString(doc.Body)
	if !strings.HasSuffix(doc.Body, "\n") {
		builder.WriteString("\n")
	}

	return builder.String()
}

func parseListValue(value, key string) ([]string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, key
	}

	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value, "["), "]"))
		if value == "" {
			return []string{}, ""
		}

		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			part = unquote(strings.TrimSpace(part))
			if part != "" {
				result = append(result, part)
			}
		}
		return result, ""
	}

	return []string{unquote(value)}, ""
}

func writeList(builder *strings.Builder, key string, values []string) {
	if len(values) == 0 {
		fmt.Fprintf(builder, "%s: []\n", key)
		return
	}

	fmt.Fprintf(builder, "%s:\n", key)
	for _, value := range values {
		fmt.Fprintf(builder, "  - %s\n", value)
	}
}

func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
