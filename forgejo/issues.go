package forgejo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Comment struct {
	ID      int64  `json:"id"`
	Body    string `json:"body"`
	User    User   `json:"user"`
	HTMLURL string `json:"html_url"`
	Created string `json:"created_at"`
	Updated string `json:"updated_at"`
}

type CreateCommentRequest struct {
	Body string `json:"body"`
}

func (c *Client) ListIssueComments(owner, repo string, number, page, limit int) ([]Comment, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", owner, repo, number)
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	httpReq, err := c.newRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var comments []Comment
	if err := c.do(httpReq, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

func (c *Client) CreateIssueComment(owner, repo string, number int, req CreateCommentRequest) (*Comment, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/issues/%d/comments", owner, repo, number), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := c.do(httpReq, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

func (c *Client) EditIssueComment(owner, repo string, commentID int64, req CreateCommentRequest) (*Comment, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("PATCH", fmt.Sprintf("/repos/%s/%s/issues/comments/%d", owner, repo, commentID), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := c.do(httpReq, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

func (c *Client) DeleteIssueComment(owner, repo string, commentID int64) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/comments/%d", owner, repo, commentID), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

type SearchIssuesOptions struct {
	State           string
	Labels          []string
	Milestone       string
	Priority        string
	Type            string
	Since           string
	Before          string
	Assigned        bool
	Created         bool
	Mentioned       bool
	ReviewRequested bool
	Owner           string
	Team            string
	Query           string
	Sort            string
	Direction       string
	Limit           int
	Page            int
}

func (c *Client) SearchIssues(opts SearchIssuesOptions) ([]Issue, error) {
	params := url.Values{}
	if opts.State != "" {
		params.Set("state", opts.State)
	}
	if len(opts.Labels) > 0 {
		params.Set("labels", strings.Join(opts.Labels, ","))
	}
	if opts.Milestone != "" {
		params.Set("milestone", opts.Milestone)
	}
	if opts.Priority != "" {
		params.Set("priority", opts.Priority)
	}
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}
	if opts.Since != "" {
		params.Set("since", opts.Since)
	}
	if opts.Before != "" {
		params.Set("before", opts.Before)
	}
	if opts.Assigned {
		params.Set("assigned", "true")
	}
	if opts.Created {
		params.Set("created", "true")
	}
	if opts.Mentioned {
		params.Set("mentioned", "true")
	}
	if opts.ReviewRequested {
		params.Set("review_requested", "true")
	}
	if opts.Owner != "" {
		params.Set("owner", opts.Owner)
	}
	if opts.Team != "" {
		params.Set("team", opts.Team)
	}
	if opts.Query != "" {
		params.Set("q", opts.Query)
	}
	if opts.Sort != "" {
		params.Set("sort", opts.Sort)
	}
	if opts.Direction != "" {
		params.Set("direction", opts.Direction)
	}
	if opts.Limit > 0 {
		params.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Page > 0 {
		params.Set("page", strconv.Itoa(opts.Page))
	}

	path := "/repos/issues/search"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	httpReq, err := c.newRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := c.do(httpReq, &issues); err != nil {
		return nil, err
	}
	return issues, nil
}

func (c *Client) ListIssueLabels(owner, repo string, number int) ([]Label, error) {
	httpReq, err := c.newRequest("GET", fmt.Sprintf("/repos/%s/%s/issues/%d/labels", owner, repo, number), nil)
	if err != nil {
		return nil, err
	}

	var labels []Label
	if err := c.do(httpReq, &labels); err != nil {
		return nil, err
	}
	return labels, nil
}

type IssueLabelsRequest struct {
	Labels []int64 `json:"labels"`
}

func (c *Client) ReplaceIssueLabels(owner, repo string, number int, labelIDs []int64) ([]Label, error) {
	body, err := json.Marshal(IssueLabelsRequest{Labels: labelIDs})
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("PUT", fmt.Sprintf("/repos/%s/%s/issues/%d/labels", owner, repo, number), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var labels []Label
	if err := c.do(httpReq, &labels); err != nil {
		return nil, err
	}
	return labels, nil
}

func (c *Client) AddIssueLabels(owner, repo string, number int, labelIDs []int64) ([]Label, error) {
	body, err := json.Marshal(IssueLabelsRequest{Labels: labelIDs})
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/issues/%d/labels", owner, repo, number), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var labels []Label
	if err := c.do(httpReq, &labels); err != nil {
		return nil, err
	}
	return labels, nil
}

func (c *Client) RemoveIssueLabel(owner, repo string, number int, labelID int64) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/%d/labels/%d", owner, repo, number, labelID), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

func (c *Client) RemoveAllIssueLabels(owner, repo string, number int) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/%d/labels", owner, repo, number), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

type CreateLabelRequest struct {
	Name        string `json:"name"`
	Color       string `json:"color,omitempty"`
	Description string `json:"description,omitempty"`
}

func (c *Client) CreateLabel(owner, repo string, req CreateLabelRequest) (*Label, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/labels", owner, repo), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var label Label
	if err := c.do(httpReq, &label); err != nil {
		return nil, err
	}
	return &label, nil
}

type EditLabelRequest struct {
	Name        *string `json:"name,omitempty"`
	Color       *string `json:"color,omitempty"`
	Description *string `json:"description,omitempty"`
}

func (c *Client) EditLabel(owner, repo string, labelID int64, req EditLabelRequest) (*Label, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("PATCH", fmt.Sprintf("/repos/%s/%s/labels/%d", owner, repo, labelID), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var label Label
	if err := c.do(httpReq, &label); err != nil {
		return nil, err
	}
	return &label, nil
}

func (c *Client) DeleteLabel(owner, repo string, labelID int64) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/labels/%d", owner, repo, labelID), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

type IssueDependencyRequest struct {
	Index int64  `json:"index"`
	Owner string `json:"owner,omitempty"`
	Repo  string `json:"repo,omitempty"`
}

func (c *Client) ListIssueDependencies(owner, repo string, number int) ([]Issue, error) {
	httpReq, err := c.newRequest("GET", fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", owner, repo, number), nil)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := c.do(httpReq, &issues); err != nil {
		return nil, err
	}
	return issues, nil
}

func (c *Client) AddIssueDependency(owner, repo string, number int, req IssueDependencyRequest) (*Issue, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", owner, repo, number), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := c.do(httpReq, &issue); err != nil {
		return nil, err
	}
	return &issue, nil
}

func (c *Client) RemoveIssueDependency(owner, repo string, number int, req IssueDependencyRequest) error {
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", owner, repo, number), bytes.NewReader(body))
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

func (c *Client) PinIssue(owner, repo string, number int) error {
	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/issues/%d/pin", owner, repo, number), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

func (c *Client) UnpinIssue(owner, repo string, number int) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/%d/pin", owner, repo, number), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

func (c *Client) SubscribeIssue(owner, repo string, number int, user string) error {
	httpReq, err := c.newRequest("PUT", fmt.Sprintf("/repos/%s/%s/issues/%d/subscriptions/%s", owner, repo, number, url.PathEscape(user)), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}

func (c *Client) UnsubscribeIssue(owner, repo string, number int, user string) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/issues/%d/subscriptions/%s", owner, repo, number, url.PathEscape(user)), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}
