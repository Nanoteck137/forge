package forgejo

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestListMilestonesWithState(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/milestones" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("state"); got != "all" {
			t.Fatalf("state = %q", got)
		}

		_ = json.NewEncoder(w).Encode([]Milestone{{ID: 5, Title: "0.1.0"}})
	})

	milestones, err := client.ListMilestonesWithState("owner", "repo", "all")
	if err != nil {
		t.Fatalf("ListMilestonesWithState: %v", err)
	}
	if len(milestones) != 1 || milestones[0].Title != "0.1.0" {
		t.Fatalf("unexpected milestones: %#v", milestones)
	}
}

func TestMilestoneDueOnJSON(t *testing.T) {
	body, err := json.Marshal(CreateMilestoneRequest{
		Title:   "0.1.0",
		DueDate: "2026-12-31T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}

	var request map[string]any
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	if _, ok := request["due_on"]; !ok {
		t.Fatalf("due_on missing from %s", body)
	}
	if _, ok := request["due_date"]; ok {
		t.Fatalf("unexpected due_date in %s", body)
	}

	var milestone Milestone
	if err := json.Unmarshal([]byte(`{"due_on":"2026-12-31T00:00:00Z"}`), &milestone); err != nil {
		t.Fatal(err)
	}
	if milestone.DueDate != "2026-12-31T00:00:00Z" {
		t.Fatalf("due date = %q", milestone.DueDate)
	}
}

func TestCreateMilestone(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/repos/owner/repo/milestones" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var req CreateMilestoneRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatal(err)
		}
		if req.Title != "0.1.0" || req.DueDate != "2026-12-31" {
			t.Fatalf("request = %#v", req)
		}

		_ = json.NewEncoder(w).Encode(Milestone{ID: 5, Title: req.Title, DueDate: req.DueDate})
	})

	milestone, err := client.CreateMilestone("owner", "repo", CreateMilestoneRequest{
		Title:   "0.1.0",
		DueDate: "2026-12-31",
	})
	if err != nil {
		t.Fatalf("CreateMilestone: %v", err)
	}
	if milestone.ID != 5 {
		t.Fatalf("unexpected milestone: %#v", milestone)
	}
}

func TestEditMilestone(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/repos/owner/repo/milestones/5" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req["title"] != "0.2.0" || req["state"] != "closed" {
			t.Fatalf("request = %#v", req)
		}

		_ = json.NewEncoder(w).Encode(Milestone{ID: 5, Title: "0.2.0", State: "closed"})
	})

	title := "0.2.0"
	state := "closed"
	milestone, err := client.EditMilestone("owner", "repo", 5, EditMilestoneRequest{
		Title: &title,
		State: &state,
	})
	if err != nil {
		t.Fatalf("EditMilestone: %v", err)
	}
	if milestone.Title != "0.2.0" || milestone.State != "closed" {
		t.Fatalf("unexpected milestone: %#v", milestone)
	}
}

func TestDeleteMilestone(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v1/repos/owner/repo/milestones/5" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := client.DeleteMilestone("owner", "repo", 5); err != nil {
		t.Fatalf("DeleteMilestone: %v", err)
	}
}
