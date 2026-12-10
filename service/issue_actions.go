package service

import (
	"fmt"

	"github.com/nanoteck137/forge/forgejo"
)

type ListIssueDependenciesInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
}

func ListIssueDependencies(input ListIssueDependenciesInput) ([]forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.ListIssueDependencies(input.Owner, input.Repo, input.Number)
}

type AddIssueDependencyInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int

	DependencyOwner  string
	DependencyRepo   string
	DependencyNumber int
}

func AddIssueDependency(input AddIssueDependencyInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)
	return client.AddIssueDependency(input.Owner, input.Repo, input.Number, forgejo.IssueDependencyRequest{
		Index: int64(input.DependencyNumber),
		Owner: input.DependencyOwner,
		Repo:  input.DependencyRepo,
	})
}

type RemoveIssueDependencyInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int

	DependencyOwner  string
	DependencyRepo   string
	DependencyNumber int
}

func RemoveIssueDependency(input RemoveIssueDependencyInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	if err := client.RemoveIssueDependency(input.Owner, input.Repo, input.Number, forgejo.IssueDependencyRequest{
		Index: int64(input.DependencyNumber),
		Owner: input.DependencyOwner,
		Repo:  input.DependencyRepo,
	}); err != nil {
		return nil, err
	}

	return client.GetIssue(input.Owner, input.Repo, input.Number)
}

type PinIssueInput struct {
	Server string
	Token  string
	Owner  string
	Repo   string
	Number int
	Pinned bool
}

func PinIssue(input PinIssueInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	var err error
	if input.Pinned {
		err = client.PinIssue(input.Owner, input.Repo, input.Number)
	} else {
		err = client.UnpinIssue(input.Owner, input.Repo, input.Number)
	}
	if err != nil {
		return nil, err
	}

	return client.GetIssue(input.Owner, input.Repo, input.Number)
}

type SubscribeIssueInput struct {
	Server    string
	Token     string
	Owner     string
	Repo      string
	Number    int
	User      string
	Subscribe bool
}

func SubscribeIssue(input SubscribeIssueInput) (*forgejo.Issue, error) {
	client := forgejo.NewClient(input.Server, input.Token)

	user := input.User
	if user == "" {
		current, err := client.GetCurrentUser()
		if err != nil {
			return nil, fmt.Errorf("getting current user: %w", err)
		}
		user = current.Login
	}

	var err error
	if input.Subscribe {
		err = client.SubscribeIssue(input.Owner, input.Repo, input.Number, user)
	} else {
		err = client.UnsubscribeIssue(input.Owner, input.Repo, input.Number, user)
	}
	if err != nil {
		return nil, err
	}

	return client.GetIssue(input.Owner, input.Repo, input.Number)
}
