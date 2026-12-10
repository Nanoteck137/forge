package service

import (
	"github.com/nanoteck137/forge/forgejo"
)

type SearchIssuesInput struct {
	Server          string
	Token           string
	Owner           string
	State           string
	Labels          []string
	LabelMode       string
	ExcludeLabels   []string
	Milestone       string
	Type            string
	Since           string
	Before          string
	Assigned        bool
	Created         bool
	Mentioned       bool
	ReviewRequested bool
	Query           string
	Sort            string
	Direction       string
	Limit           int
	Page            int
}

func SearchIssues(input SearchIssuesInput) (*ListIssuesResult, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	issueType := input.Type
	if issueType == "" {
		issueType = "issues"
	}

	issuesList, err := client.SearchIssues(forgejo.SearchIssuesOptions{
		State:           input.State,
		Labels:          input.Labels,
		Milestone:       input.Milestone,
		Type:            issueType,
		Since:           input.Since,
		Before:          input.Before,
		Assigned:        input.Assigned,
		Created:         input.Created,
		Mentioned:       input.Mentioned,
		ReviewRequested: input.ReviewRequested,
		Owner:           input.Owner,
		Query:           input.Query,
		Sort:            input.Sort,
		Direction:       input.Direction,
		Limit:           input.Limit,
		Page:            input.Page,
	})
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
			for _, label := range issue.Labels {
				if exclude[label.Name] {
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

func SearchAllIssues(input SearchIssuesInput) (*ListIssuesResult, error) {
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

		result, err := SearchIssues(pageInput)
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
