package main

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
)

type parsedIssueRef struct {
	Owner  string
	Repo   string
	Number int
}

// parseRepoRef accepts "repo" or "owner/repo". For URLs it uses the last two
// path segments.
func parseRepoRef(raw string) (owner, repo string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", false
	}

	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", "", false
		}
		raw = strings.Trim(u.Path, "/")
	}

	raw = strings.TrimSuffix(raw, ".git")
	parts := strings.Split(raw, "/")
	if len(parts) < 2 {
		return "", "", false
	}

	owner = parts[len(parts)-2]
	repo = parts[len(parts)-1]
	if owner == "" || repo == "" {
		return "", "", false
	}

	return owner, repo, true
}

func parseIssueRef(raw string) (parsedIssueRef, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return parsedIssueRef{}, output.Usagef("issue reference is required")
	}

	if strings.Contains(raw, "://") {
		return parseIssueURL(raw)
	}

	if hash := strings.LastIndex(raw, "#"); hash >= 0 {
		left := strings.TrimSpace(raw[:hash])
		number, err := parseIssueNumber(raw[hash+1:])
		if err != nil {
			return parsedIssueRef{}, err
		}

		ref := parsedIssueRef{Number: number}
		if left != "" {
			if owner, repo, ok := parseRepoRef(left); ok {
				ref.Owner = owner
				ref.Repo = repo
			} else {
				ref.Repo = left
			}
		}
		return ref, nil
	}

	number, err := parseIssueNumber(raw)
	if err != nil {
		return parsedIssueRef{}, err
	}
	return parsedIssueRef{Number: number}, nil
}

func parseIssueURL(raw string) (parsedIssueRef, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return parsedIssueRef{}, output.Usagef("invalid issue URL: %s", raw)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, part := range parts {
		if part != "issues" && part != "pulls" {
			continue
		}
		if i < 2 || i+1 >= len(parts) {
			break
		}
		number, err := parseIssueNumber(parts[i+1])
		if err != nil {
			return parsedIssueRef{}, err
		}
		return parsedIssueRef{
			Owner:  parts[i-2],
			Repo:   parts[i-1],
			Number: number,
		}, nil
	}

	return parsedIssueRef{}, output.Usagef("could not parse issue reference from URL: %s", raw)
}

func parseIssueNumber(raw string) (int, error) {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "#")
	number, err := strconv.Atoi(raw)
	if err != nil || number <= 0 {
		return 0, output.Usagef("invalid issue number: %s", raw)
	}
	return number, nil
}

func requireRepo(cfg ResolvedConfig) (string, string, error) {
	owner := cfg.Owner
	repo := cfg.Repo

	if repo == "" {
		return "", "", output.Usagef("repository required: use --repo [owner/]repo or run inside a git repository")
	}

	if owner == "" {
		if cfg.Token == "" {
			return "", "", output.Usagef("repository owner required: use --repo owner/repo or --owner")
		}

		user, err := service.GetCurrentUser(service.GetCurrentUserInput{
			Server: cfg.Server,
			Token:  cfg.Token,
		})
		if err != nil {
			return "", "", output.Wrap(err, "getting current user")
		}
		owner = user.Login
	}

	return owner, repo, nil
}

func resolveIssueRef(cfg ResolvedConfig, raw string) (string, string, int, error) {
	ref, err := parseIssueRef(raw)
	if err != nil {
		return "", "", 0, err
	}

	if ref.Owner == "" {
		ref.Owner = cfg.Owner
	}
	if ref.Repo == "" {
		ref.Repo = cfg.Repo
	}

	if ref.Owner == "" || ref.Repo == "" {
		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return "", "", 0, err
		}
		if ref.Owner == "" {
			ref.Owner = owner
		}
		if ref.Repo == "" {
			ref.Repo = repo
		}
	}

	return ref.Owner, ref.Repo, ref.Number, nil
}
