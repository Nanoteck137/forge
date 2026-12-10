package service

import (
	"fmt"
	"strings"

	"github.com/nanoteck137/forge/forgejo"
)

type ListLabelsInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
}

func ListLabels(input ListLabelsInput) ([]forgejo.Label, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.ListLabels(input.Owner, input.Repo)
}

type CreateLabelInput struct {
	Server      string
	Token       string
	Owner       string
	Repo        string
	Name        string
	Color       string
	Description string
}

func CreateLabel(input CreateLabelInput) (*forgejo.Label, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("label name is required")
	}

	color, err := normalizeLabelColor(input.Color)
	if err != nil {
		return nil, err
	}

	client := forgejo.NewClient(input.Server, input.Token)
	return client.CreateLabel(input.Owner, input.Repo, forgejo.CreateLabelRequest{
		Name:        input.Name,
		Color:       color,
		Description: input.Description,
	})
}

type EditLabelInput struct {
	Server      string
	Token       string
	Owner       string
	Repo        string
	Name        string
	NewName     *string
	Color       *string
	Description *string
}

func EditLabel(input EditLabelInput) (*forgejo.Label, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	label, err := findLabel(client, input.Owner, input.Repo, input.Name)
	if err != nil {
		return nil, err
	}

	req := forgejo.EditLabelRequest{
		Name:        input.NewName,
		Description: input.Description,
	}

	if input.Color != nil {
		color, err := normalizeLabelColor(*input.Color)
		if err != nil {
			return nil, err
		}
		req.Color = &color
	}

	return client.EditLabel(input.Owner, input.Repo, label.ID, req)
}

type DeleteLabelInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Name   string
}

func DeleteLabel(input DeleteLabelInput) error {
	client := forgejo.NewClient(input.Server, input.Token)

	label, err := findLabel(client, input.Owner, input.Repo, input.Name)
	if err != nil {
		return err
	}

	return client.DeleteLabel(input.Owner, input.Repo, label.ID)
}

type LabelPreset struct {
	Name        string
	Color       string
	Description string
}

type InitLabelsInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Preset string
	DryRun bool
}

type InitLabelsResult struct {
	Preset   string          `json:"preset"`
	Created  []forgejo.Label `json:"created"`
	Existing []string        `json:"existing"`
}

func InitLabels(input InitLabelsInput) (*InitLabelsResult, error) {
	preset := input.Preset
	if preset == "" {
		preset = "watchbook"
	}

	labels, err := LabelPresets(preset)
	if err != nil {
		return nil, err
	}

	client := forgejo.NewClient(input.Server, input.Token)
	existingLabels, err := client.ListLabels(input.Owner, input.Repo)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}

	existing := make(map[string]bool, len(existingLabels))
	for _, label := range existingLabels {
		existing[label.Name] = true
	}

	result := &InitLabelsResult{
		Preset:   preset,
		Created:  []forgejo.Label{},
		Existing: []string{},
	}
	for _, presetLabel := range labels {
		if existing[presetLabel.Name] {
			result.Existing = append(result.Existing, presetLabel.Name)
			continue
		}

		label := forgejo.Label{
			Name:        presetLabel.Name,
			Color:       presetLabel.Color,
			Description: presetLabel.Description,
		}

		if !input.DryRun {
			created, err := client.CreateLabel(input.Owner, input.Repo, forgejo.CreateLabelRequest{
				Name:        presetLabel.Name,
				Color:       presetLabel.Color,
				Description: presetLabel.Description,
			})
			if err != nil {
				return nil, fmt.Errorf("creating label %q: %w", presetLabel.Name, err)
			}
			label = *created
		}

		result.Created = append(result.Created, label)
	}

	return result, nil
}

func LabelPresets(name string) ([]LabelPreset, error) {
	switch name {
	case "watchbook":
		return watchbookLabelPreset, nil
	default:
		return nil, fmt.Errorf("unknown label preset: %q", name)
	}
}

var watchbookLabelPreset = []LabelPreset{
	{Name: "type/feature", Color: "1f883d", Description: "New capability"},
	{Name: "type/bug", Color: "d73a4a", Description: "Defect or regression"},
	{Name: "type/design", Color: "6f42c1", Description: "Design or research work"},
	{Name: "type/chore", Color: "6e7781", Description: "Maintenance or cleanup"},
	{Name: "type/research", Color: "0969da", Description: "Investigation or spike"},

	{Name: "area/backend", Color: "0e8a16", Description: "Backend service or API"},
	{Name: "area/frontend", Color: "1d76db", Description: "Frontend application"},
	{Name: "area/ui", Color: "5319e7", Description: "User interface and design"},
	{Name: "area/metadata", Color: "006b75", Description: "Metadata and providers"},
	{Name: "area/downloads", Color: "b60205", Description: "Downloads and imports"},
	{Name: "area/tracking", Color: "fbca04", Description: "Tracking and watch history"},
	{Name: "area/import", Color: "c2e0c6", Description: "External imports"},
	{Name: "area/infra", Color: "bfd4f2", Description: "Build, deploy, and infrastructure"},

	{Name: "priority/critical", Color: "b60205", Description: "Blocking or urgent"},
	{Name: "priority/high", Color: "d93f0b", Description: "Important, do soon"},
	{Name: "priority/normal", Color: "fbca04", Description: "Default priority"},
	{Name: "priority/low", Color: "0e8a16", Description: "Nice to have"},

	{Name: "status/blocked", Color: "d73a4a", Description: "Blocked by something else"},
	{Name: "status/needs-decision", Color: "d4c5f9", Description: "Needs a human decision"},
	{Name: "status/in-progress", Color: "1d76db", Description: "Currently being worked on"},
	{Name: "status/review", Color: "5319e7", Description: "Ready for review"},

	{Name: "agent/ready", Color: "0e8a16", Description: "Specified enough for an agent to start"},
	{Name: "agent/claimed", Color: "1d76db", Description: "Claimed by an agent"},
	{Name: "agent/needs-human", Color: "d93f0b", Description: "Needs human input"},
}

func findLabel(client *forgejo.Client, owner, repo, name string) (*forgejo.Label, error) {
	if name == "" {
		return nil, fmt.Errorf("label name is required")
	}

	labels, err := client.ListLabels(owner, repo)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}

	for _, label := range labels {
		if label.Name == name {
			return &label, nil
		}
	}

	return nil, fmt.Errorf("label not found: %q", name)
}

func normalizeLabelColor(color string) (string, error) {
	color = strings.TrimSpace(color)
	color = strings.TrimPrefix(color, "#")
	if len(color) != 6 {
		return "", fmt.Errorf("label color must be a 6-digit hex value")
	}
	for _, r := range color {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return "", fmt.Errorf("label color must be a 6-digit hex value")
		}
	}
	return strings.ToLower(color), nil
}
