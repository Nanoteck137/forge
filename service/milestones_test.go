package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nanoteck137/forge/forgejo"
)

func TestEditMilestoneResolvesTitle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/milestones":
			if got := r.URL.Query().Get("state"); got != "all" {
				t.Fatalf("state = %q", got)
			}
			_ = json.NewEncoder(w).Encode([]forgejo.Milestone{
				{ID: 5, Title: "0.1.0", State: "open"},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/repos/owner/repo/milestones/5":
			var req forgejo.EditMilestoneRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			if req.Title == nil || *req.Title != "0.2.0" {
				t.Fatalf("request = %#v", req)
			}
			if req.State == nil || *req.State != "closed" {
				t.Fatalf("request = %#v", req)
			}
			_ = json.NewEncoder(w).Encode(forgejo.Milestone{ID: 5, Title: "0.2.0", State: "closed"})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	title := "0.2.0"
	state := "closed"
	milestone, err := EditMilestone(EditMilestoneInput{
		Server:   server.URL,
		Owner:    "owner",
		Repo:     "repo",
		Title:    "0.1.0",
		NewTitle: &title,
		State:    &state,
	})
	if err != nil {
		t.Fatalf("EditMilestone: %v", err)
	}
	if milestone.Title != "0.2.0" || milestone.State != "closed" {
		t.Fatalf("unexpected milestone: %#v", milestone)
	}
}

func TestDeleteMilestoneResolvesTitle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/milestones":
			_ = json.NewEncoder(w).Encode([]forgejo.Milestone{{ID: 5, Title: "0.1.0"}})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/repos/owner/repo/milestones/5":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	if err := DeleteMilestone(DeleteMilestoneInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Title:  "0.1.0",
	}); err != nil {
		t.Fatalf("DeleteMilestone: %v", err)
	}
}
