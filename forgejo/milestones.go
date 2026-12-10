package forgejo

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type CreateMilestoneRequest struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	DueDate     string `json:"due_date,omitempty"`
}

func (c *Client) CreateMilestone(owner, repo string, req CreateMilestoneRequest) (*Milestone, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("POST", fmt.Sprintf("/repos/%s/%s/milestones", owner, repo), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var milestone Milestone
	if err := c.do(httpReq, &milestone); err != nil {
		return nil, err
	}
	return &milestone, nil
}

func (c *Client) GetMilestone(owner, repo string, id int64) (*Milestone, error) {
	httpReq, err := c.newRequest("GET", fmt.Sprintf("/repos/%s/%s/milestones/%d", owner, repo, id), nil)
	if err != nil {
		return nil, err
	}

	var milestone Milestone
	if err := c.do(httpReq, &milestone); err != nil {
		return nil, err
	}
	return &milestone, nil
}

type EditMilestoneRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
	State       *string `json:"state,omitempty"`
}

func (c *Client) EditMilestone(owner, repo string, id int64, req EditMilestoneRequest) (*Milestone, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := c.newRequest("PATCH", fmt.Sprintf("/repos/%s/%s/milestones/%d", owner, repo, id), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var milestone Milestone
	if err := c.do(httpReq, &milestone); err != nil {
		return nil, err
	}
	return &milestone, nil
}

func (c *Client) DeleteMilestone(owner, repo string, id int64) error {
	httpReq, err := c.newRequest("DELETE", fmt.Sprintf("/repos/%s/%s/milestones/%d", owner, repo, id), nil)
	if err != nil {
		return err
	}

	return c.do(httpReq, nil)
}
