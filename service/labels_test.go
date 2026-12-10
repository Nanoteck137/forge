package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nanoteck137/forge/forgejo"
)

func TestInitLabelsCreatesMissingAndSkipsExisting(t *testing.T) {
	preset, err := LabelPresets("watchbook")
	if err != nil {
		t.Fatal(err)
	}

	var created []forgejo.CreateLabelRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/owner/repo/labels":
			_ = json.NewEncoder(w).Encode([]forgejo.Label{
				{ID: 1, Name: "type/feature"},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/owner/repo/labels":
			var req forgejo.CreateLabelRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			created = append(created, req)
			_ = json.NewEncoder(w).Encode(forgejo.Label{ID: int64(len(created) + 1), Name: req.Name, Color: req.Color})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	result, err := InitLabels(InitLabelsInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Preset: "watchbook",
	})
	if err != nil {
		t.Fatalf("InitLabels: %v", err)
	}

	if len(result.Created) != len(preset)-1 {
		t.Fatalf("created = %d, want %d", len(result.Created), len(preset)-1)
	}
	if len(result.Existing) != 1 || result.Existing[0] != "type/feature" {
		t.Fatalf("existing = %#v", result.Existing)
	}
	if len(created) != len(preset)-1 {
		t.Fatalf("requests = %d", len(created))
	}
	for _, req := range created {
		if req.Name == "type/feature" {
			t.Fatalf("existing label was created again")
		}
		if len(req.Color) != 6 || req.Color[0] == '#' {
			t.Fatalf("unexpected color: %q", req.Color)
		}
	}
}

func TestInitLabelsDryRunDoesNotCreate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/repos/owner/repo/labels" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode([]forgejo.Label{})
	}))
	defer server.Close()

	result, err := InitLabels(InitLabelsInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Preset: "watchbook",
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("InitLabels: %v", err)
	}
	if len(result.Created) == 0 {
		t.Fatal("expected planned labels")
	}
	if len(result.Existing) != 0 {
		t.Fatalf("existing = %#v", result.Existing)
	}
}

func TestCreateLabelNormalizesColor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/repos/owner/repo/labels" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var req forgejo.CreateLabelRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Color != "abcdef" {
			t.Fatalf("color = %q", req.Color)
		}

		_ = json.NewEncoder(w).Encode(forgejo.Label{ID: 1, Name: req.Name, Color: req.Color})
	}))
	defer server.Close()

	_, err := CreateLabel(CreateLabelInput{
		Server: server.URL,
		Owner:  "owner",
		Repo:   "repo",
		Name:   "bug",
		Color:  "#ABCDEF",
	})
	if err != nil {
		t.Fatalf("CreateLabel: %v", err)
	}
}

func TestUnknownLabelPreset(t *testing.T) {
	if _, err := LabelPresets("missing"); err == nil {
		t.Fatal("expected an error")
	}
}
