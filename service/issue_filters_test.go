package service

import "testing"

func TestNormalizeIssueSort(t *testing.T) {
	tests := []struct {
		sort      string
		direction string
		want      string
	}{
		{sort: "", direction: "", want: ""},
		{sort: "", direction: "asc", want: "oldest"},
		{sort: "created", direction: "asc", want: "oldest"},
		{sort: "created", direction: "desc", want: "latest"},
		{sort: "updated", direction: "asc", want: "leastupdate"},
		{sort: "updated", direction: "desc", want: "recentupdate"},
		{sort: "comments", direction: "asc", want: "leastcomment"},
		{sort: "comments", direction: "desc", want: "mostcomment"},
		{sort: "due", direction: "asc", want: "nearduedate"},
		{sort: "due", direction: "desc", want: "farduedate"},
		{sort: "relevance", want: "relevance"},
	}

	for _, test := range tests {
		if got := normalizeIssueSort(test.sort, test.direction); got != test.want {
			t.Fatalf("normalizeIssueSort(%q, %q) = %q, want %q", test.sort, test.direction, got, test.want)
		}
	}
}

func TestNormalizeIssueType(t *testing.T) {
	tests := map[string]string{
		"":       "issues",
		"issue":  "issues",
		"issues": "issues",
		"pr":     "pulls",
		"pulls":  "pulls",
		"all":    "",
	}

	for input, want := range tests {
		if got := normalizeIssueType(input); got != want {
			t.Fatalf("normalizeIssueType(%q) = %q, want %q", input, got, want)
		}
	}
}
