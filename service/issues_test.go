package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/nanoteck137/forge/forgejo"
)

func TestCreateIssueSignIsOptional(t *testing.T) {
	var bodies []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var req forgejo.CreateIssueRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, req.Body)

		_ = json.NewEncoder(w).Encode(forgejo.Issue{Number: 1, Title: req.Title, Body: req.Body})
	}))
	defer server.Close()

	_, err := CreateIssue(CreateIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Title:  "plain",
		Body:   "body",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = CreateIssue(CreateIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Title:  "signed",
		Body:   "body",
		Sign:   true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 2 {
		t.Fatalf("got %d requests", len(bodies))
	}
	if bodies[0] != "body" {
		t.Fatalf("unsigned body = %q", bodies[0])
	}
	if !strings.Contains(bodies[1], "_Created by forge_") {
		t.Fatalf("signed body = %q", bodies[1])
	}
}

func TestCreateIssueNormalizesDueDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var req forgejo.CreateIssueRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.DueDate != "2026-12-31T00:00:00Z" {
			t.Fatalf("due date = %q", req.DueDate)
		}

		_ = json.NewEncoder(w).Encode(forgejo.Issue{Number: 1, DueDate: req.DueDate})
	}))
	defer server.Close()

	if _, err := CreateIssue(CreateIssueInput{
		Server:  server.URL,
		Owner:   "owner",
		Repo:    "repo",
		Title:   "due date",
		DueDate: "2026-12-31",
	}); err != nil {
		t.Fatalf("CreateIssue: %v", err)
	}
}

func TestEditIssueClearsDueDate(t *testing.T) {
	var patched map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/repos/owner/repo/issues/1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(forgejo.Issue{Number: 1})
	}))
	defer server.Close()

	if _, err := EditIssue(EditIssueInput{
		Server:       server.URL,
		Owner:        "owner",
		Repo:         "repo",
		Number:       1,
		ClearDueDate: true,
	}); err != nil {
		t.Fatalf("EditIssue: %v", err)
	}

	if patched["unset_due_date"] != true {
		t.Fatalf("patch = %#v", patched)
	}
	if _, ok := patched["due_date"]; ok {
		t.Fatalf("due_date should be omitted: %#v", patched)
	}
}

func TestFilterIssuesByLabels(t *testing.T) {
	issues := []forgejo.Issue{
		{Number: 1, Labels: []forgejo.Label{{Name: "bug"}, {Name: "backend"}}},
		{Number: 2, Labels: []forgejo.Label{{Name: "bug"}}},
		{Number: 3, Labels: []forgejo.Label{{Name: "frontend"}}},
	}

	and := filterIssuesByLabels(issues, []string{"bug", "backend"}, "and")
	if len(and) != 1 || and[0].Number != 1 {
		t.Fatalf("and filter = %#v", and)
	}

	or := filterIssuesByLabels(issues, []string{"bug", "frontend"}, "or")
	if len(or) != 3 {
		t.Fatalf("or filter = %#v", or)
	}

	if got := filterIssuesByLabels(issues, []string{"bug"}, ""); len(got) != 3 {
		t.Fatalf("empty mode should not filter: %#v", got)
	}
}

func TestListAllIssuesContinuesAfterExcludedPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		page := r.URL.Query().Get("page")
		if r.URL.Query().Get("limit") != "50" {
			t.Fatalf("limit = %q", r.URL.Query().Get("limit"))
		}

		switch page {
		case "1":
			issues := make([]forgejo.Issue, 0, 50)
			for i := 1; i <= 50; i++ {
				issues = append(issues, forgejo.Issue{
					Number: i,
					Labels: []forgejo.Label{{Name: "skip"}},
				})
			}
			_ = json.NewEncoder(w).Encode(issues)
		case "2":
			_ = json.NewEncoder(w).Encode([]forgejo.Issue{
				{Number: 51, Labels: []forgejo.Label{{Name: "keep"}}},
			})
		default:
			t.Fatalf("unexpected page: %q", page)
		}
	}))
	defer server.Close()

	result, err := ListAllIssues(ListIssuesInput{
		Server:        server.URL,
		Owner:         "owner",
		Repo:          "repo",
		ExcludeLabels: []string{"skip"},
	})
	if err != nil {
		t.Fatalf("ListAllIssues: %v", err)
	}
	if len(result.Issues) != 1 || result.Issues[0].Number != 51 {
		t.Fatalf("unexpected issues: %#v", result.Issues)
	}
}

func TestEditIssueUpdatesFieldsLabelsAndAssignees(t *testing.T) {
	var patched map[string]any
	var addedLabels []int64
	var removedLabel int64

	issue := forgejo.Issue{
		Number:    1,
		Title:     "old title",
		Labels:    []forgejo.Label{{ID: 2, Name: "old"}},
		Assignees: []forgejo.User{{Login: "alice"}},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/issues/1":
			_ = json.NewEncoder(w).Encode(issue)

		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/labels":
			_ = json.NewEncoder(w).Encode([]forgejo.Label{
				{ID: 1, Name: "bug"},
				{ID: 2, Name: "old"},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/milestones":
			_ = json.NewEncoder(w).Encode([]forgejo.Milestone{})

		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/repos/owner/repo/issues/1":
			if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
				t.Fatal(err)
			}
			issue.Title = "new title"
			issue.Body = "new body"
			issue.Assignees = []forgejo.User{{Login: "alice"}, {Login: "bob"}}
			_ = json.NewEncoder(w).Encode(issue)

		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/owner/repo/issues/1/labels":
			var req forgejo.IssueLabelsRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			addedLabels = req.Labels
			_ = json.NewEncoder(w).Encode([]forgejo.Label{{ID: 1, Name: "bug"}})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/repos/owner/repo/issues/1/labels/"):
			removedLabel = 2
			w.WriteHeader(http.StatusNoContent)

		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	title := "new title"
	body := "new body"
	state := "open"

	result, err := EditIssue(EditIssueInput{
		Server:          server.URL,
		Owner:           "owner",
		Repo:            "repo",
		Number:          1,
		Title:           &title,
		Body:            &body,
		State:           &state,
		AddLabels:       []string{"bug"},
		RemoveLabels:    []string{"old"},
		AddAssignees:    []string{"bob"},
		RemoveAssignees: nil,
	})
	if err != nil {
		t.Fatalf("EditIssue: %v", err)
	}
	if result == nil || result.Number != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}

	if patched["title"] != "new title" || patched["body"] != "new body" || patched["state"] != "open" {
		t.Fatalf("patch = %#v", patched)
	}
	if got, want := patched["assignees"], []any{"alice", "bob"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("assignees = %#v, want %#v", got, want)
	}
	if got, want := addedLabels, []int64{1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("added labels = %#v, want %#v", got, want)
	}
	if removedLabel != 2 {
		t.Fatalf("removed label = %d, want 2", removedLabel)
	}
}
