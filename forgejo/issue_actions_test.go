package forgejo

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestIssueDependencies(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/owner/repo/issues/1/dependencies" {
			t.Fatalf("path = %s", r.URL.Path)
		}

		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode([]Issue{{Number: 2, Title: "dependency"}})
		case http.MethodPost:
			var req IssueDependencyRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			if req.Index != 2 || req.Owner != "other" || req.Repo != "project" {
				t.Fatalf("request = %#v", req)
			}
			_ = json.NewEncoder(w).Encode(Issue{Number: 2, Title: "dependency"})
		case http.MethodDelete:
			var req IssueDependencyRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			if req.Index != 2 {
				t.Fatalf("request = %#v", req)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected method: %s", r.Method)
		}
	})

	issues, err := client.ListIssueDependencies("owner", "repo", 1)
	if err != nil {
		t.Fatalf("ListIssueDependencies: %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("unexpected issues: %#v", issues)
	}

	dependency, err := client.AddIssueDependency("owner", "repo", 1, IssueDependencyRequest{
		Index: 2,
		Owner: "other",
		Repo:  "project",
	})
	if err != nil {
		t.Fatalf("AddIssueDependency: %v", err)
	}
	if dependency.Number != 2 {
		t.Fatalf("unexpected dependency: %#v", dependency)
	}

	if err := client.RemoveIssueDependency("owner", "repo", 1, IssueDependencyRequest{Index: 2}); err != nil {
		t.Fatalf("RemoveIssueDependency: %v", err)
	}
}

func TestIssuePinAndSubscription(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1/pin" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1/pin" && r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1/subscriptions/alice" && r.Method == http.MethodPut:
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/repos/owner/repo/issues/1/subscriptions/alice" && r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})

	if err := client.PinIssue("owner", "repo", 1); err != nil {
		t.Fatalf("PinIssue: %v", err)
	}
	if err := client.UnpinIssue("owner", "repo", 1); err != nil {
		t.Fatalf("UnpinIssue: %v", err)
	}
	if err := client.SubscribeIssue("owner", "repo", 1, "alice"); err != nil {
		t.Fatalf("SubscribeIssue: %v", err)
	}
	if err := client.UnsubscribeIssue("owner", "repo", 1, "alice"); err != nil {
		t.Fatalf("UnsubscribeIssue: %v", err)
	}
}
