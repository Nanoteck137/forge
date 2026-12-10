package main

import "testing"

func TestParseRepoRef(t *testing.T) {
	tests := []struct {
		input string
		owner string
		repo  string
		ok    bool
	}{
		{input: "owner/repo", owner: "owner", repo: "repo", ok: true},
		{input: "owner/repo.git", owner: "owner", repo: "repo", ok: true},
		{input: "https://forgejo.example/owner/repo", owner: "owner", repo: "repo", ok: true},
		{input: "repo", ok: false},
		{input: "", ok: false},
	}

	for _, test := range tests {
		owner, repo, ok := parseRepoRef(test.input)
		if owner != test.owner || repo != test.repo || ok != test.ok {
			t.Fatalf("parseRepoRef(%q) = (%q, %q, %v), want (%q, %q, %v)",
				test.input, owner, repo, ok, test.owner, test.repo, test.ok)
		}
	}
}

func TestParseIssueRef(t *testing.T) {
	tests := []struct {
		input  string
		owner  string
		repo   string
		number int
	}{
		{input: "123", number: 123},
		{input: "#42", number: 42},
		{input: "owner/repo#7", owner: "owner", repo: "repo", number: 7},
		{input: "https://forgejo.example/owner/repo/issues/9", owner: "owner", repo: "repo", number: 9},
		{input: "https://forgejo.example/owner/repo/pulls/10", owner: "owner", repo: "repo", number: 10},
	}

	for _, test := range tests {
		ref, err := parseIssueRef(test.input)
		if err != nil {
			t.Fatalf("parseIssueRef(%q): %v", test.input, err)
		}
		if ref.Owner != test.owner || ref.Repo != test.repo || ref.Number != test.number {
			t.Fatalf("parseIssueRef(%q) = %#v", test.input, ref)
		}
	}
}

func TestParseIssueRefInvalid(t *testing.T) {
	for _, input := range []string{"", "abc", "#0", "owner/repo#nope"} {
		if _, err := parseIssueRef(input); err == nil {
			t.Fatalf("parseIssueRef(%q) should fail", input)
		}
	}
}

func TestResolveIssueRefFallsBackToConfig(t *testing.T) {
	cfg := ResolvedConfig{Owner: "owner", Repo: "repo"}

	owner, repo, number, err := resolveIssueRef(cfg, "#5")
	if err != nil {
		t.Fatal(err)
	}
	if owner != "owner" || repo != "repo" || number != 5 {
		t.Fatalf("got %s/%s#%d", owner, repo, number)
	}
}

func TestResolveIssueRefCrossRepo(t *testing.T) {
	cfg := ResolvedConfig{}

	owner, repo, number, err := resolveIssueRef(cfg, "other/project#12")
	if err != nil {
		t.Fatal(err)
	}
	if owner != "other" || repo != "project" || number != 12 {
		t.Fatalf("got %s/%s#%d", owner, repo, number)
	}
}

func TestResolveIssueRefRequiresRepo(t *testing.T) {
	if _, _, _, err := resolveIssueRef(ResolvedConfig{}, "#1"); err == nil {
		t.Fatal("expected an error for a bare issue reference without a repository")
	}
}
