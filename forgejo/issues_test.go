package forgejo

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return NewClient(server.URL, "test-token")
}

func TestListIssueComments(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/issues/7/comments" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Fatalf("page = %q, want 2", got)
		}
		if got := r.URL.Query().Get("limit"); got != "50" {
			t.Fatalf("limit = %q, want 50", got)
		}
		if got := r.Header.Get("Authorization"); got != "token test-token" {
			t.Fatalf("authorization = %q", got)
		}

		_ = json.NewEncoder(w).Encode([]Comment{
			{ID: 1, Body: "hello", User: User{Login: "alice"}},
		})
	})

	comments, err := client.ListIssueComments("owner", "repo", 7, 2, 50)
	if err != nil {
		t.Fatalf("ListIssueComments: %v", err)
	}
	if len(comments) != 1 || comments[0].Body != "hello" || comments[0].User.Login != "alice" {
		t.Fatalf("unexpected comments: %#v", comments)
	}
}

func TestCreateIssueComment(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/issues/7/comments" {
			t.Fatalf("path = %s", r.URL.Path)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var req CreateCommentRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatal(err)
		}
		if req.Body != "a comment" {
			t.Fatalf("body = %q", req.Body)
		}

		_ = json.NewEncoder(w).Encode(Comment{ID: 9, Body: req.Body})
	})

	comment, err := client.CreateIssueComment("owner", "repo", 7, CreateCommentRequest{Body: "a comment"})
	if err != nil {
		t.Fatalf("CreateIssueComment: %v", err)
	}
	if comment.ID != 9 || comment.Body != "a comment" {
		t.Fatalf("unexpected comment: %#v", comment)
	}
}

func TestListIssuesQuery(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Fatalf("path = %s", r.URL.Path)
		}

		query := r.URL.Query()
		checks := map[string]string{
			"labels":       "bug,help wanted",
			"assigned_by":  "alice",
			"milestones":   "0.1.0",
			"created_by":   "bob",
			"mentioned_by": "carol",
			"type":         "issues",
			"sort":         "recentupdate",
			"since":        "2026-01-01T00:00:00Z",
			"before":       "2026-12-31T00:00:00Z",
			"limit":        "10",
			"page":         "2",
		}
		for key, want := range checks {
			if got := query.Get(key); got != want {
				t.Fatalf("%s = %q, want %q", key, got, want)
			}
		}

		_ = json.NewEncoder(w).Encode([]Issue{{Number: 4, Title: "filtered"}})
	})

	issues, err := client.ListIssues("owner", "repo", ListIssuesOptions{
		State:       "open",
		Labels:      []string{"bug", "help wanted"},
		Assignee:    "alice",
		Milestone:   "0.1.0",
		Type:        "issues",
		Sort:        "recentupdate",
		Since:       "2026-01-01T00:00:00Z",
		Before:      "2026-12-31T00:00:00Z",
		CreatedBy:   "bob",
		MentionedBy: "carol",
		Limit:       10,
		Page:        2,
	})
	if err != nil {
		t.Fatalf("ListIssues: %v", err)
	}
	if len(issues) != 1 || issues[0].Number != 4 {
		t.Fatalf("unexpected issues: %#v", issues)
	}
}

func TestSearchIssuesQuery(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/issues/search" {
			t.Fatalf("path = %s", r.URL.Path)
		}

		query := r.URL.Query()
		checks := map[string]string{
			"state":            "open",
			"labels":           "bug,help wanted",
			"assigned":         "true",
			"created":          "true",
			"mentioned":        "true",
			"review_requested": "true",
			"q":                "failure",
			"type":             "issues",
			"sort":             "recentupdate",
			"since":            "2026-01-01T00:00:00Z",
			"before":           "2026-12-31T00:00:00Z",
			"owner":            "owner",
			"limit":            "10",
			"page":             "3",
		}
		for key, want := range checks {
			if got := query.Get(key); got != want {
				t.Fatalf("%s = %q, want %q", key, got, want)
			}
		}

		_ = json.NewEncoder(w).Encode([]Issue{{Number: 4, Title: "failure"}})
	})

	issues, err := client.SearchIssues(SearchIssuesOptions{
		State:           "open",
		Labels:          []string{"bug", "help wanted"},
		Assigned:        true,
		Created:         true,
		Mentioned:       true,
		ReviewRequested: true,
		Query:           "failure",
		Type:            "issues",
		Sort:            "recentupdate",
		Since:           "2026-01-01T00:00:00Z",
		Before:          "2026-12-31T00:00:00Z",
		Owner:           "owner",
		Limit:           10,
		Page:            3,
	})
	if err != nil {
		t.Fatalf("SearchIssues: %v", err)
	}
	if len(issues) != 1 || issues[0].Number != 4 {
		t.Fatalf("unexpected issues: %#v", issues)
	}
}

func TestEditIssueRequestIncludesEmptyValues(t *testing.T) {
	empty := ""
	assignees := []string{}

	body, err := json.Marshal(EditIssueRequest{
		Body:      &empty,
		Assignees: &assignees,
	})
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}

	if value, ok := got["body"]; !ok || value != "" {
		t.Fatalf("body = %#v, want empty string", got["body"])
	}
	if _, ok := got["assignees"]; !ok {
		t.Fatalf("assignees missing from %s", body)
	}
	if _, ok := got["title"]; ok {
		t.Fatalf("title should be omitted: %s", body)
	}
}

func TestEditIssueRequestUnsetDueDate(t *testing.T) {
	body, err := json.Marshal(EditIssueRequest{UnsetDueDate: true})
	if err != nil {
		t.Fatal(err)
	}

	var request map[string]any
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	if request["unset_due_date"] != true {
		t.Fatalf("request = %#v", request)
	}
	if _, ok := request["due_date"]; ok {
		t.Fatalf("due_date should be omitted: %s", body)
	}
}

func TestAPIError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"not found"}`, http.StatusNotFound)
	})

	_, err := client.GetIssue("owner", "repo", 1)
	if err == nil {
		t.Fatal("expected an error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.Status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", apiErr.Status)
	}
}
