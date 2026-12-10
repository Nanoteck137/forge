package service

import (
	"fmt"

	"github.com/nanoteck137/forge/forgejo"
)

type ListMilestonesInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	State  string
}

func ListMilestones(input ListMilestonesInput) ([]forgejo.Milestone, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.ListMilestonesWithState(input.Owner, input.Repo, input.State)
}

type GetMilestoneInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Title  string
}

func GetMilestone(input GetMilestoneInput) (*forgejo.Milestone, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	id, err := client.ResolveMilestoneID(input.Owner, input.Repo, input.Title)
	if err != nil {
		return nil, err
	}
	if id == 0 {
		return nil, fmt.Errorf("milestone title is required")
	}

	return client.GetMilestone(input.Owner, input.Repo, id)
}

type CreateMilestoneInput struct {
	Server      string
	Token       string
	Owner       string
	Repo        string
	Title       string
	Description string
	DueDate     string
}

func CreateMilestone(input CreateMilestoneInput) (*forgejo.Milestone, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("milestone title is required")
	}

	dueDate, err := normalizeDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	client := forgejo.NewClient(input.Server, input.Token)
	return client.CreateMilestone(input.Owner, input.Repo, forgejo.CreateMilestoneRequest{
		Title:       input.Title,
		Description: input.Description,
		DueDate:     dueDate,
	})
}

type EditMilestoneInput struct {
	Server      string
	Token       string
	Owner       string
	Repo        string
	Title       string
	NewTitle    *string
	Description *string
	DueDate     *string
	State       *string
}

func EditMilestone(input EditMilestoneInput) (*forgejo.Milestone, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	id, err := client.ResolveMilestoneID(input.Owner, input.Repo, input.Title)
	if err != nil {
		return nil, err
	}
	if id == 0 {
		return nil, fmt.Errorf("milestone title is required")
	}

	var dueDate *string
	if input.DueDate != nil {
		normalized, err := normalizeDueDate(*input.DueDate)
		if err != nil {
			return nil, err
		}
		dueDate = &normalized
	}

	return client.EditMilestone(input.Owner, input.Repo, id, forgejo.EditMilestoneRequest{
		Title:       input.NewTitle,
		Description: input.Description,
		DueDate:     dueDate,
		State:       input.State,
	})
}

type DeleteMilestoneInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Title  string
}

func DeleteMilestone(input DeleteMilestoneInput) error {
	client := forgejo.NewClient(input.Server, input.Token)

	id, err := client.ResolveMilestoneID(input.Owner, input.Repo, input.Title)
	if err != nil {
		return err
	}
	if id == 0 {
		return fmt.Errorf("milestone title is required")
	}

	return client.DeleteMilestone(input.Owner, input.Repo, id)
}
