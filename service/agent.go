package service

import (
	"fmt"
	"sort"
	"time"

	"github.com/nanoteck137/forge/forgejo"
)

type NextIssueInput struct {
	Server     string
	Token      string
	Owner      string
	Repo       string
	AllRepos   bool
	ReadyLabel string
}

func NextIssue(input NextIssueInput) (*forgejo.Issue, error) {
	readyLabel := input.ReadyLabel
	if readyLabel == "" {
		readyLabel = "agent/ready"
	}

	var result *ListIssuesResult
	var err error

	if input.AllRepos {
		owner := ""
		if input.Owner != "" {
			owner = input.Owner
		}
		result, err = SearchAllIssues(SearchIssuesInput{
			Server: input.Server,
			Token:  input.Token,
			Owner:  owner,
			State:  "open",
			Labels: []string{readyLabel},
			Type:   "issues",
		})
	} else {
		result, err = ListAllIssues(ListIssuesInput{
			Server: input.Server,
			Token:  input.Token,
			Owner:  input.Owner,
			Repo:   input.Repo,
			State:  "open",
			Type:   "issues",
		})
	}
	if err != nil {
		return nil, err
	}

	candidates := make([]forgejo.Issue, 0, len(result.Issues))
	for _, issue := range result.Issues {
		if len(issue.Assignees) > 0 {
			continue
		}
		if !hasIssueLabel(issue, readyLabel) {
			continue
		}
		if hasIssueLabel(issue, "status/blocked") || hasIssueLabel(issue, "agent/needs-human") {
			continue
		}
		candidates = append(candidates, issue)
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	sortNextIssues(candidates)
	return &candidates[0], nil
}

type ClaimIssueInput struct {
	Server  string
	Token   string
	Owner   string
	Repo    string
	Number  int
	Force   bool
	Comment string
}

type ClaimIssueResult struct {
	Issue *forgejo.Issue
	User  string
}

func ClaimIssue(input ClaimIssueInput) (*ClaimIssueResult, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	current, err := client.GetCurrentUser()
	if err != nil {
		return nil, fmt.Errorf("getting current user: %w", err)
	}

	issue, err := client.GetIssue(input.Owner, input.Repo, input.Number)
	if err != nil {
		return nil, fmt.Errorf("fetching issue: %w", err)
	}

	if issue.PullRequest != nil {
		return nil, NewConflictError(fmt.Sprintf("#%d is a pull request, not an issue", issue.Number))
	}
	if issue.State != "open" {
		return nil, NewConflictError(fmt.Sprintf("issue #%d is not open", issue.Number))
	}

	if !input.Force {
		for _, assignee := range issue.Assignees {
			if assignee.Login != current.Login {
				return nil, NewConflictError(fmt.Sprintf("issue #%d is already assigned to %s", issue.Number, assignee.Login))
			}
		}
	}

	addLabels, err := existingIssueLabels(client, input.Owner, input.Repo, "agent/claimed", "status/in-progress")
	if err != nil {
		return nil, err
	}

	issue, err = EditIssue(EditIssueInput{
		Server:       input.Server,
		Token:        input.Token,
		Owner:        input.Owner,
		Repo:         input.Repo,
		Number:       input.Number,
		SetAssignees: []string{current.Login},
		AddLabels:    addLabels,
	})
	if err != nil {
		return nil, err
	}

	if input.Comment != "" {
		if _, err := CreateIssueComment(CreateIssueCommentInput{
			Server: input.Server,
			Token:  input.Token,
			Owner:  input.Owner,
			Repo:   input.Repo,
			Number: input.Number,
			Body:   input.Comment,
		}); err != nil {
			return nil, fmt.Errorf("adding claim comment: %w", err)
		}
	}

	return &ClaimIssueResult{Issue: issue, User: current.Login}, nil
}

type ReleaseIssueInput struct {
	Server  string
	Token   string
	Owner   string
	Repo    string
	Number  int
	Comment string
}

type ReleaseIssueResult struct {
	Issue *forgejo.Issue
	User  string
}

func ReleaseIssue(input ReleaseIssueInput) (*ReleaseIssueResult, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	current, err := client.GetCurrentUser()
	if err != nil {
		return nil, fmt.Errorf("getting current user: %w", err)
	}

	issue, err := client.GetIssue(input.Owner, input.Repo, input.Number)
	if err != nil {
		return nil, fmt.Errorf("fetching issue: %w", err)
	}

	if issue.PullRequest != nil {
		return nil, NewConflictError(fmt.Sprintf("#%d is a pull request, not an issue", issue.Number))
	}

	assignees := make([]string, 0, len(issue.Assignees))
	for _, assignee := range issue.Assignees {
		if assignee.Login != current.Login {
			assignees = append(assignees, assignee.Login)
		}
	}

	removeLabels, err := existingIssueLabels(client, input.Owner, input.Repo, "agent/claimed", "status/in-progress")
	if err != nil {
		return nil, err
	}

	issue, err = EditIssue(EditIssueInput{
		Server:       input.Server,
		Token:        input.Token,
		Owner:        input.Owner,
		Repo:         input.Repo,
		Number:       input.Number,
		SetAssignees: assignees,
		RemoveLabels: removeLabels,
	})
	if err != nil {
		return nil, err
	}

	if input.Comment != "" {
		if _, err := CreateIssueComment(CreateIssueCommentInput{
			Server: input.Server,
			Token:  input.Token,
			Owner:  input.Owner,
			Repo:   input.Repo,
			Number: input.Number,
			Body:   input.Comment,
		}); err != nil {
			return nil, fmt.Errorf("adding release comment: %w", err)
		}
	}

	return &ReleaseIssueResult{Issue: issue, User: current.Login}, nil
}

type IssueContextInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
}

type IssueContext struct {
	Issue        *forgejo.Issue      `json:"issue"`
	Comments     []forgejo.Comment   `json:"comments"`
	Dependencies []forgejo.Issue     `json:"dependencies"`
	Repository   *forgejo.Repository `json:"repository,omitempty"`
	User         *forgejo.User       `json:"user,omitempty"`
}

func GetIssueContext(input IssueContextInput) (*IssueContext, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	issue, err := client.GetIssue(input.Owner, input.Repo, input.Number)
	if err != nil {
		return nil, fmt.Errorf("fetching issue: %w", err)
	}

	comments, err := listAllIssueComments(client, input.Owner, input.Repo, input.Number)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}

	dependencies, err := client.ListIssueDependencies(input.Owner, input.Repo, input.Number)
	if err != nil {
		return nil, fmt.Errorf("listing dependencies: %w", err)
	}

	repository, err := client.GetRepository(input.Owner, input.Repo)
	if err != nil {
		return nil, fmt.Errorf("fetching repository: %w", err)
	}

	if comments == nil {
		comments = []forgejo.Comment{}
	}
	if dependencies == nil {
		dependencies = []forgejo.Issue{}
	}

	context := &IssueContext{
		Issue:        issue,
		Comments:     comments,
		Dependencies: dependencies,
		Repository:   repository,
	}

	if input.Token != "" {
		user, err := client.GetCurrentUser()
		if err != nil {
			return nil, fmt.Errorf("getting current user: %w", err)
		}
		context.User = user
	}

	return context, nil
}

func existingIssueLabels(client *forgejo.Client, owner, repo string, names ...string) ([]string, error) {
	labels, err := client.ListLabels(owner, repo)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}

	existing := make(map[string]bool, len(labels))
	for _, label := range labels {
		existing[label.Name] = true
	}

	result := make([]string, 0, len(names))
	for _, name := range names {
		if existing[name] {
			result = append(result, name)
		}
	}
	return result, nil
}

func listAllIssueComments(client *forgejo.Client, owner, repo string, number int) ([]forgejo.Comment, error) {
	const pageSize = 100

	var all []forgejo.Comment
	for page := 1; ; page++ {
		comments, err := client.ListIssueComments(owner, repo, number, page, pageSize)
		if err != nil {
			return nil, err
		}

		all = append(all, comments...)
		if len(comments) < pageSize {
			break
		}
	}

	return all, nil
}

func hasIssueLabel(issue forgejo.Issue, name string) bool {
	for _, label := range issue.Labels {
		if label.Name == name {
			return true
		}
	}
	return false
}

func sortNextIssues(issues []forgejo.Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		left, right := issues[i], issues[j]

		leftPriority := issuePriority(left)
		rightPriority := issuePriority(right)
		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}

		leftDue := issueMilestoneDue(left)
		rightDue := issueMilestoneDue(right)
		if !leftDue.IsZero() || !rightDue.IsZero() {
			if leftDue.IsZero() {
				return false
			}
			if rightDue.IsZero() {
				return true
			}
			if !leftDue.Equal(rightDue) {
				return leftDue.Before(rightDue)
			}
		}

		leftUpdated := parseIssueTime(left.Updated)
		rightUpdated := parseIssueTime(right.Updated)
		if !leftUpdated.Equal(rightUpdated) {
			return leftUpdated.After(rightUpdated)
		}

		return left.Number < right.Number
	})
}

func issuePriority(issue forgejo.Issue) int {
	priorities := map[string]int{
		"priority/critical": 0,
		"priority/high":     1,
		"priority/normal":   2,
		"priority/low":      3,
	}

	best := 4
	for _, label := range issue.Labels {
		if priority, ok := priorities[label.Name]; ok && priority < best {
			best = priority
		}
	}
	return best
}

func issueMilestoneDue(issue forgejo.Issue) time.Time {
	if issue.Milestone == nil || issue.Milestone.DueDate == "" {
		return time.Time{}
	}

	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if parsed, err := time.Parse(layout, issue.Milestone.DueDate); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func parseIssueTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
