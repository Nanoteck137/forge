package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/nanoteck137/forge/forgejo"
)

func TestSortNextIssues(t *testing.T) {
	issues := []forgejo.Issue{
		{Number: 1, Updated: "2026-01-01T00:00:00Z", Labels: []forgejo.Label{{Name: "priority/low"}}},
		{Number: 2, Updated: "2026-01-02T00:00:00Z", Labels: []forgejo.Label{{Name: "priority/critical"}}},
		{Number: 3, Updated: "2026-01-03T00:00:00Z", Labels: []forgejo.Label{{Name: "priority/high"}}, Milestone: &forgejo.Milestone{DueDate: "2026-02-01"}},
		{Number: 4, Updated: "2026-01-04T00:00:00Z", Labels: []forgejo.Label{{Name: "priority/high"}}, Milestone: &forgejo.Milestone{DueDate: "2026-01-15"}},
		{Number: 5, Updated: "2026-01-05T00:00:00Z"},
	}

	sortNextIssues(issues)

	got := []int{issues[0].Number, issues[1].Number, issues[2].Number, issues[3].Number, issues[4].Number}
	want := []int{2, 4, 3, 1, 5}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %#v, want %#v", got, want)
	}
}

func TestNextIssueFiltersAndSorts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("type") != "issues" || r.URL.Query().Get("state") != "open" {
			t.Fatalf("query = %s", r.URL.RawQuery)
		}

		_ = json.NewEncoder(w).Encode([]forgejo.Issue{
			{Number: 1, State: "open", Assignees: []forgejo.User{{Login: "alice"}}, Labels: []forgejo.Label{{Name: "agent/ready"}}},
			{Number: 2, State: "open", Labels: []forgejo.Label{{Name: "type/bug"}}},
			{Number: 3, State: "open", Labels: []forgejo.Label{{Name: "agent/ready"}, {Name: "priority/normal"}}},
			{Number: 4, State: "open", Labels: []forgejo.Label{{Name: "agent/ready"}, {Name: "priority/high"}}},
			{Number: 5, State: "open", Labels: []forgejo.Label{{Name: "agent/ready"}, {Name: "status/blocked"}}},
			{Number: 6, State: "open", Labels: []forgejo.Label{{Name: "agent/ready"}, {Name: "agent/needs-human"}}},
		})
	}))
	defer server.Close()

	issue, err := NextIssue(NextIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
	})
	if err != nil {
		t.Fatalf("NextIssue: %v", err)
	}
	if issue == nil || issue.Number != 4 {
		t.Fatalf("issue = %#v", issue)
	}
}

func TestClaimIssueConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/user":
			_ = json.NewEncoder(w).Encode(forgejo.User{Login: "alice"})
		case "/api/v1/repos/owner/repo/issues/1":
			_ = json.NewEncoder(w).Encode(forgejo.Issue{
				Number:    1,
				State:     "open",
				Assignees: []forgejo.User{{Login: "bob"}},
			})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := ClaimIssue(ClaimIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Number: 1,
	})
	if err == nil {
		t.Fatal("expected a conflict")
	}

	var statusErr *StatusError
	if !errors.As(err, &statusErr) || statusErr.Status != http.StatusConflict {
		t.Fatalf("error = %#v", err)
	}
}

func TestClaimIssueForce(t *testing.T) {
	var patched map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/user":
			_ = json.NewEncoder(w).Encode(forgejo.User{Login: "alice"})
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(forgejo.Issue{
				Number:    1,
				State:     "open",
				Assignees: []forgejo.User{{Login: "bob"}},
			})
		case r.URL.Path == "/api/v1/repos/owner/repo/labels":
			_ = json.NewEncoder(w).Encode([]forgejo.Label{
				{ID: 1, Name: "agent/claimed"},
				{ID: 2, Name: "status/in-progress"},
			})
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1" && r.Method == http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
				t.Fatal(err)
			}
			_ = json.NewEncoder(w).Encode(forgejo.Issue{
				Number:    1,
				Assignees: []forgejo.User{{Login: "alice"}},
				Labels:    []forgejo.Label{{Name: "agent/claimed"}, {Name: "status/in-progress"}},
			})
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1/labels":
			_ = json.NewEncoder(w).Encode([]forgejo.Label{{ID: 1, Name: "agent/claimed"}, {ID: 2, Name: "status/in-progress"}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	result, err := ClaimIssue(ClaimIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Number: 1,
		Force:  true,
	})
	if err != nil {
		t.Fatalf("ClaimIssue: %v", err)
	}
	if result.User != "alice" || result.Issue == nil {
		t.Fatalf("result = %#v", result)
	}
	if got, want := patched["assignees"], []any{"alice"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("assignees = %#v, want %#v", got, want)
	}
}

func TestReleaseIssue(t *testing.T) {
	assignees := []forgejo.User{{Login: "alice"}, {Login: "bob"}}
	var patched map[string]any
	removed := []int64{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/user":
			_ = json.NewEncoder(w).Encode(forgejo.User{Login: "alice"})
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(forgejo.Issue{
				Number:    1,
				Assignees: assignees,
				Labels:    []forgejo.Label{{ID: 1, Name: "agent/claimed"}, {ID: 2, Name: "status/in-progress"}},
			})
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1" && r.Method == http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
				t.Fatal(err)
			}
			assignees = []forgejo.User{{Login: "bob"}}
			_ = json.NewEncoder(w).Encode(forgejo.Issue{
				Number:    1,
				Assignees: assignees,
				Labels:    []forgejo.Label{{ID: 1, Name: "agent/claimed"}, {ID: 2, Name: "status/in-progress"}},
			})
		case r.URL.Path == "/api/v1/repos/owner/repo/labels":
			_ = json.NewEncoder(w).Encode([]forgejo.Label{
				{ID: 1, Name: "agent/claimed"},
				{ID: 2, Name: "status/in-progress"},
			})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/repos/owner/repo/issues/1/labels/"):
			rawID := strings.TrimPrefix(r.URL.Path, "/api/v1/repos/owner/repo/issues/1/labels/")
			id, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				t.Fatalf("invalid label id: %q", rawID)
			}
			removed = append(removed, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	result, err := ReleaseIssue(ReleaseIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Number: 1,
	})
	if err != nil {
		t.Fatalf("ReleaseIssue: %v", err)
	}
	if result.User != "alice" || result.Issue == nil {
		t.Fatalf("result = %#v", result)
	}
	if got, want := patched["assignees"], []any{"bob"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("assignees = %#v, want %#v", got, want)
	}
	if len(removed) != 2 {
		t.Fatalf("removed labels = %#v", removed)
	}
}

func TestGetIssueContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/repos/owner/repo/issues/1":
			_ = json.NewEncoder(w).Encode(forgejo.Issue{Number: 1, Title: "issue"})
		case "/api/v1/repos/owner/repo/issues/1/comments":
			_ = json.NewEncoder(w).Encode([]forgejo.Comment{{ID: 1, Body: "comment"}})
		case "/api/v1/repos/owner/repo/issues/1/dependencies":
			_ = json.NewEncoder(w).Encode([]forgejo.Issue{{Number: 2, Title: "dependency"}})
		case "/api/v1/repos/owner/repo":
			_ = json.NewEncoder(w).Encode(forgejo.Repository{FullName: "owner/repo"})
		case "/api/v1/user":
			_ = json.NewEncoder(w).Encode(forgejo.User{Login: "alice"})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	context, err := GetIssueContext(IssueContextInput{
		Server: server.URL,
		Token:  "token",
		Owner:  "owner",
		Repo:   "repo",
		Number: 1,
	})
	if err != nil {
		t.Fatalf("GetIssueContext: %v", err)
	}
	if context.Issue.Number != 1 || len(context.Comments) != 1 || len(context.Dependencies) != 1 {
		t.Fatalf("context = %#v", context)
	}
	if context.Repository == nil || context.User == nil || context.User.Login != "alice" {
		t.Fatalf("context metadata = %#v", context)
	}
}

func TestCreateIssueDeduped(t *testing.T) {
	var issues []forgejo.Issue
	posts := 0
	var createdBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/issues":
			_ = json.NewEncoder(w).Encode(issues)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/owner/repo/issues":
			posts++
			var req forgejo.CreateIssueRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			createdBody = req.Body
			issue := forgejo.Issue{Number: 1, Title: req.Title, Body: req.Body}
			issues = append(issues, issue)
			_ = json.NewEncoder(w).Encode(issue)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	input := CreateIssueInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Title:  "dedupe",
		Body:   "body",
	}

	first, err := CreateIssueDeduped(input, "key-1")
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if !first.Created || posts != 1 {
		t.Fatalf("first = %#v, posts = %d", first, posts)
	}
	if !strings.Contains(createdBody, "<!-- forge:key=key-1 -->") {
		t.Fatalf("body = %q", createdBody)
	}

	second, err := CreateIssueDeduped(input, "key-1")
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.Created || posts != 1 {
		t.Fatalf("second = %#v, posts = %d", second, posts)
	}
	if second.Issue.Number != 1 {
		t.Fatalf("issue = %#v", second.Issue)
	}
}
