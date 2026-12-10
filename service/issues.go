package service

import (
	"fmt"
	"strings"

	"github.com/nanoteck137/forge/forgejo"
)

type ListIssuesInput struct {
	Server        string
	Token         string
	Owner         string
	Repo          string
	State         string
	Labels        []string
	LabelMode     string
	ExcludeLabels []string
	Assignee      string
	Author        string
	Mentioned     string
	Milestone     string
	Type          string
	Query         string
	Sort          string
	Direction     string
	Since         string
	Before        string
	Limit         int
	Page          int
}

type ListIssuesResult struct {
	Issues   []forgejo.Issue
	RawCount int
}

func ListIssues(input ListIssuesInput) (*ListIssuesResult, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	var labelIDs []int64
	if len(input.Labels) > 0 {
		var err error
		labelIDs, err = client.ResolveLabels(input.Owner, input.Repo, input.Labels)
		if err != nil {
			return nil, fmt.Errorf("resolving labels: %w", err)
		}
	}

	milestoneID, err := client.ResolveMilestone(input.Owner, input.Repo, input.Milestone)
	if err != nil {
		return nil, fmt.Errorf("resolving milestone: %w", err)
	}

	issueType := input.Type
	if issueType == "" {
		issueType = "issues"
	}

	opts := forgejo.ListIssuesOptions{
		State:       input.State,
		Labels:      labelIDs,
		Assignee:    input.Assignee,
		Milestone:   milestoneID,
		Type:        issueType,
		Query:       input.Query,
		Sort:        input.Sort,
		Direction:   input.Direction,
		Since:       input.Since,
		Before:      input.Before,
		CreatedBy:   input.Author,
		MentionedBy: input.Mentioned,
		Limit:       input.Limit,
		Page:        input.Page,
	}

	issuesList, err := client.ListIssues(input.Owner, input.Repo, opts)
	if err != nil {
		return nil, err
	}

	rawCount := len(issuesList)
	issuesList = filterIssuesByLabels(issuesList, input.Labels, input.LabelMode)

	if len(input.ExcludeLabels) > 0 {
		exclude := make(map[string]bool, len(input.ExcludeLabels))
		for _, name := range input.ExcludeLabels {
			exclude[name] = true
		}

		filtered := make([]forgejo.Issue, 0, len(issuesList))
		for _, issue := range issuesList {
			keep := true
			for _, l := range issue.Labels {
				if exclude[l.Name] {
					keep = false
					break
				}
			}
			if keep {
				filtered = append(filtered, issue)
			}
		}
		issuesList = filtered
	}

	return &ListIssuesResult{Issues: issuesList, RawCount: rawCount}, nil
}

func ListAllIssues(input ListIssuesInput) (*ListIssuesResult, error) {
	const pageSize = 50

	max := input.Limit
	page := input.Page
	if page < 1 {
		page = 1
	}

	var all []forgejo.Issue
	for {
		pageInput := input
		pageInput.Page = page
		pageInput.Limit = pageSize

		result, err := ListIssues(pageInput)
		if err != nil {
			return nil, err
		}

		all = append(all, result.Issues...)
		if max > 0 && len(all) >= max {
			all = all[:max]
			break
		}
		if result.RawCount < pageSize {
			break
		}

		page++
	}

	return &ListIssuesResult{Issues: all}, nil
}

type CreateIssueInput struct {
	Server    string
	Token     string
	Owner     string
	Repo      string
	Title     string
	Body      string
	Labels    []string
	Milestone string
	Assignees []string
	DueDate   string
	Sign      bool
}

func CreateIssue(input CreateIssueInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	labelIDs, err := client.ResolveLabels(input.Owner, input.Repo, input.Labels)
	if err != nil {
		return nil, fmt.Errorf("resolving labels: %w", err)
	}

	milestoneID, err := client.ResolveMilestone(input.Owner, input.Repo, input.Milestone)
	if err != nil {
		return nil, fmt.Errorf("resolving milestone: %w", err)
	}

	body := input.Body
	if input.Sign {
		if body != "" {
			body += "\n\n---\n"
		}
		body += "_Created by forge_"
	}

	dueDate, err := normalizeDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	req := forgejo.CreateIssueRequest{
		Title:     input.Title,
		Body:      body,
		Assignees: input.Assignees,
		Milestone: milestoneID,
		Labels:    labelIDs,
		DueDate:   dueDate,
	}

	return client.CreateIssue(input.Owner, input.Repo, req)
}

type CreateIssueResult struct {
	Issue   *forgejo.Issue
	Created bool
}

func CreateIssueDeduped(input CreateIssueInput, key string) (*CreateIssueResult, error) {
	if key == "" {
		issue, err := CreateIssue(input)
		if err != nil {
			return nil, err
		}
		return &CreateIssueResult{Issue: issue, Created: true}, nil
	}

	marker, err := dedupeMarker(key)
	if err != nil {
		return nil, err
	}

	existing, err := findIssueByMarker(input, marker)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return &CreateIssueResult{Issue: existing, Created: false}, nil
	}

	body := input.Body
	if body != "" {
		body += "\n\n"
	}
	body += marker
	input.Body = body

	issue, err := CreateIssue(input)
	if err != nil {
		return nil, err
	}
	return &CreateIssueResult{Issue: issue, Created: true}, nil
}

func findIssueByMarker(input CreateIssueInput, marker string) (*forgejo.Issue, error) {
	result, err := ListAllIssues(ListIssuesInput{
		Server: input.Server,
		Token:  input.Token,
		Owner:  input.Owner,
		Repo:   input.Repo,
		State:  "all",
		Type:   "issues",
	})
	if err != nil {
		return nil, fmt.Errorf("searching for existing issue: %w", err)
	}

	for i := range result.Issues {
		if strings.Contains(result.Issues[i].Body, marker) {
			return &result.Issues[i], nil
		}
	}

	return nil, nil
}

func dedupeMarker(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("dedupe key cannot be empty")
	}
	if strings.Contains(key, "-->") {
		return "", fmt.Errorf("dedupe key cannot contain -->")
	}
	return "<!-- forge:key=" + key + " -->", nil
}

type GetIssueInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
}

func GetIssue(input GetIssueInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.GetIssue(input.Owner, input.Repo, input.Number)
}

type EditIssueInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int

	Title *string
	Body  *string
	State *string

	AddLabels    []string
	RemoveLabels []string
	SetLabels    []string

	Milestone      *string
	ClearMilestone bool

	AddAssignees    []string
	RemoveAssignees []string
	SetAssignees    []string

	DueDate      *string
	ClearDueDate bool
}

func EditIssue(input EditIssueInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	req := forgejo.EditIssueRequest{
		Title: input.Title,
		Body:  input.Body,
		State: input.State,
	}

	if input.Milestone != nil {
		id, err := client.ResolveMilestone(input.Owner, input.Repo, *input.Milestone)
		if err != nil {
			return nil, fmt.Errorf("resolving milestone: %w", err)
		}
		milestone := int64(id)
		req.Milestone = &milestone
	} else if input.ClearMilestone {
		var milestone int64
		req.Milestone = &milestone
	}

	if input.DueDate != nil {
		dueDate, err := normalizeDueDate(*input.DueDate)
		if err != nil {
			return nil, err
		}
		if dueDate == "" {
			req.UnsetDueDate = true
		} else {
			req.DueDate = &dueDate
		}
	} else if input.ClearDueDate {
		req.UnsetDueDate = true
	}

	needsCurrent := input.SetAssignees == nil && (len(input.AddAssignees) > 0 || len(input.RemoveAssignees) > 0)
	var current *forgejo.Issue
	var err error

	if input.SetAssignees != nil {
		assignees := input.SetAssignees
		req.Assignees = &assignees
	} else if needsCurrent {
		current, err = client.GetIssue(input.Owner, input.Repo, input.Number)
		if err != nil {
			return nil, fmt.Errorf("fetching issue: %w", err)
		}

		assignees := mergeAssignees(current.Assignees, input.AddAssignees, input.RemoveAssignees)
		req.Assignees = &assignees
	}

	hasPatch := req.Title != nil || req.Body != nil || req.State != nil ||
		req.Milestone != nil || req.DueDate != nil || req.UnsetDueDate || req.Assignees != nil

	labelChanged := input.SetLabels != nil || len(input.AddLabels) > 0 || len(input.RemoveLabels) > 0

	var issue *forgejo.Issue
	switch {
	case hasPatch:
		issue, err = client.EditIssue(input.Owner, input.Repo, input.Number, req)
		if err != nil {
			return nil, fmt.Errorf("editing issue: %w", err)
		}
	case current != nil:
		issue = current
	case labelChanged:
		issue, err = client.GetIssue(input.Owner, input.Repo, input.Number)
		if err != nil {
			return nil, fmt.Errorf("fetching issue: %w", err)
		}
	default:
		issue, err = client.GetIssue(input.Owner, input.Repo, input.Number)
		if err != nil {
			return nil, fmt.Errorf("fetching issue: %w", err)
		}
	}

	if input.SetLabels != nil {
		labelIDs, err := client.ResolveLabels(input.Owner, input.Repo, input.SetLabels)
		if err != nil {
			return nil, fmt.Errorf("resolving labels: %w", err)
		}
		if _, err := client.ReplaceIssueLabels(input.Owner, input.Repo, input.Number, labelIDs); err != nil {
			return nil, fmt.Errorf("setting labels: %w", err)
		}
	} else if len(input.AddLabels) > 0 || len(input.RemoveLabels) > 0 {
		existing := make(map[int64]bool, len(issue.Labels))
		for _, label := range issue.Labels {
			existing[label.ID] = true
		}

		if len(input.AddLabels) > 0 {
			labelIDs, err := client.ResolveLabels(input.Owner, input.Repo, input.AddLabels)
			if err != nil {
				return nil, fmt.Errorf("resolving labels: %w", err)
			}

			var addIDs []int64
			for _, id := range labelIDs {
				if !existing[id] {
					addIDs = append(addIDs, id)
				}
			}
			if len(addIDs) > 0 {
				if _, err := client.AddIssueLabels(input.Owner, input.Repo, input.Number, addIDs); err != nil {
					return nil, fmt.Errorf("adding labels: %w", err)
				}
			}
		}

		if len(input.RemoveLabels) > 0 {
			labelIDs, err := client.ResolveLabels(input.Owner, input.Repo, input.RemoveLabels)
			if err != nil {
				return nil, fmt.Errorf("resolving labels: %w", err)
			}
			for _, id := range labelIDs {
				if !existing[id] {
					continue
				}
				if err := client.RemoveIssueLabel(input.Owner, input.Repo, input.Number, id); err != nil {
					return nil, fmt.Errorf("removing label: %w", err)
				}
			}
		}
	}

	if labelChanged {
		issue, err = client.GetIssue(input.Owner, input.Repo, input.Number)
		if err != nil {
			return nil, fmt.Errorf("fetching issue: %w", err)
		}
	}

	return issue, nil
}

func filterIssuesByLabels(issues []forgejo.Issue, labels []string, mode string) []forgejo.Issue {
	if len(labels) == 0 || mode == "" {
		return issues
	}

	required := make(map[string]bool, len(labels))
	for _, label := range labels {
		required[label] = true
	}

	filtered := make([]forgejo.Issue, 0, len(issues))
	for _, issue := range issues {
		present := make(map[string]bool, len(issue.Labels))
		for _, label := range issue.Labels {
			present[label.Name] = true
		}

		keep := false
		switch mode {
		case "and":
			keep = true
			for label := range required {
				if !present[label] {
					keep = false
					break
				}
			}
		case "or":
			for label := range required {
				if present[label] {
					keep = true
					break
				}
			}
		default:
			return issues
		}

		if keep {
			filtered = append(filtered, issue)
		}
	}

	return filtered
}

func mergeAssignees(current []forgejo.User, add, remove []string) []string {
	seen := make(map[string]bool, len(current)+len(add))
	order := make([]string, 0, len(current)+len(add))

	for _, user := range current {
		if user.Login == "" || seen[user.Login] {
			continue
		}
		seen[user.Login] = true
		order = append(order, user.Login)
	}

	for _, user := range add {
		if user == "" || seen[user] {
			continue
		}
		seen[user] = true
		order = append(order, user)
	}

	for _, user := range remove {
		delete(seen, user)
	}

	assignees := make([]string, 0, len(order))
	for _, user := range order {
		if seen[user] {
			assignees = append(assignees, user)
		}
	}

	return assignees
}

type GetIssueCommentsInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
	Page   int
	Limit  int
}

func GetIssueComments(input GetIssueCommentsInput) ([]forgejo.Comment, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.ListIssueComments(input.Owner, input.Repo, input.Number, input.Page, input.Limit)
}

func GetAllIssueComments(input GetIssueCommentsInput) ([]forgejo.Comment, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return listAllIssueComments(client, input.Owner, input.Repo, input.Number)
}

type CreateIssueCommentInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
	Body   string
}

func CreateIssueComment(input CreateIssueCommentInput) (*forgejo.Comment, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.CreateIssueComment(input.Owner, input.Repo, input.Number, forgejo.CreateCommentRequest{
		Body: input.Body,
	})
}

type FixIssuesInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
}

type FixIssuesResult struct {
	FixedCount int
}

func FixIssues(input FixIssuesInput) (*FixIssuesResult, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	result := &FixIssuesResult{}
	page := 1
	for {
		opts := forgejo.ListIssuesOptions{
			State: "all",
			Type:  "issues",
			Limit: 100,
			Page:  page,
		}

		issuesList, err := client.ListIssues(input.Owner, input.Repo, opts)
		if err != nil {
			return nil, fmt.Errorf("listing issues: %w", err)
		}

		if len(issuesList) == 0 {
			break
		}

		for _, issue := range issuesList {
			if !strings.Contains(issue.Body, "\\n") {
				continue
			}

			newBody := strings.ReplaceAll(issue.Body, "\\n", "\n")

			req := forgejo.EditIssueRequest{Body: &newBody}
			_, err := client.EditIssue(input.Owner, input.Repo, issue.Number, req)
			if err != nil {
				continue
			}

			result.FixedCount++
		}

		page++
	}

	return result, nil
}
