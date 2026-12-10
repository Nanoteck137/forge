package service

import (
	"fmt"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/github"
)

type AuthStatusResult struct {
	Server       string
	TokenValid   bool
	Username     string
	GitHubToken  bool
	ErrorMessage string
}

func GetAuthStatus(server, token, githubToken string) (*AuthStatusResult, error) {
	result := &AuthStatusResult{
		Server:      server,
		GitHubToken: githubToken != "",
	}

	if token != "" {
		client := forgejo.NewClient(server, token)
		user, err := client.GetCurrentUser()
		if err != nil {
			result.ErrorMessage = err.Error()
		} else {
			result.TokenValid = true
			result.Username = user.Login
		}
	}

	return result, nil
}

func ValidateTokens(server, token, githubToken string) error {
	if token != "" {
		client := forgejo.NewClient(server, token)
		if _, err := client.GetCurrentUser(); err != nil {
			return fmt.Errorf("forgejo token invalid: %w", err)
		}
	}

	if githubToken != "" {
		client := github.NewGitHubClient(githubToken)
		if _, err := client.GetCurrentUser(); err != nil {
			return fmt.Errorf("github token invalid: %w", err)
		}
	}

	return nil
}
