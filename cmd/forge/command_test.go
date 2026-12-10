package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestIssueListJSONIsClean(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"login": "tester"})
		case "/api/v1/repos/owner/repo/issues":
			if got := r.URL.Query().Get("type"); got != "issues" {
				t.Fatalf("type = %q, want issues", got)
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"number": 1,
					"title":  "first",
					"state":  "open",
					"body":   "body",
					"user":   map[string]any{"login": "alice"},
				},
			})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	stdout, err := captureStdout(func() error {
		rootCmd.SetArgs([]string{
			"issue", "list",
			"--server", server.URL,
			"--token", "test-token",
			"--repo", "owner/repo",
			"--json",
		})
		return rootCmd.Execute()
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	var issues []map[string]any
	if err := json.Unmarshal([]byte(stdout), &issues); err != nil {
		t.Fatalf("output is not clean JSON: %v\n%s", err, stdout)
	}
	if len(issues) != 1 {
		t.Fatalf("got %d issues", len(issues))
	}
	if issues[0]["title"] != "first" {
		t.Fatalf("title = %#v", issues[0]["title"])
	}
	if issues[0]["body"] != "body" {
		t.Fatalf("body = %#v", issues[0]["body"])
	}
}

func captureStdout(fn func() error) (string, error) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w

	runErr := fn()

	_ = w.Close()
	os.Stdout = old

	data, readErr := io.ReadAll(r)
	_ = r.Close()
	if runErr != nil {
		return string(data), runErr
	}
	return string(data), readErr
}
