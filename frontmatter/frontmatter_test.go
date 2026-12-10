package frontmatter

import (
	"reflect"
	"testing"
)

func TestParseIssue(t *testing.T) {
	input := `---
title: Replace scheduler
labels:
  - area/backend
  - priority/high
milestone: 0.1.0
assignees:
  - alice
state: open
due_date: 2026-12-31
forge_repo: owner/repo
forge_issue: 12
---

Body text.
`

	doc, err := ParseIssue(input)
	if err != nil {
		t.Fatal(err)
	}

	if doc.Title != "Replace scheduler" {
		t.Fatalf("title = %q", doc.Title)
	}
	if !reflect.DeepEqual(doc.Labels, []string{"area/backend", "priority/high"}) {
		t.Fatalf("labels = %#v", doc.Labels)
	}
	if doc.Milestone != "0.1.0" {
		t.Fatalf("milestone = %q", doc.Milestone)
	}
	if !reflect.DeepEqual(doc.Assignees, []string{"alice"}) {
		t.Fatalf("assignees = %#v", doc.Assignees)
	}
	if doc.State != "open" || doc.DueDate != "2026-12-31" {
		t.Fatalf("state/due = %q/%q", doc.State, doc.DueDate)
	}
	if doc.ForgeRepo != "owner/repo" || doc.ForgeIssue != 12 {
		t.Fatalf("forge = %q#%d", doc.ForgeRepo, doc.ForgeIssue)
	}
	if doc.Body != "Body text.\n" {
		t.Fatalf("body = %q", doc.Body)
	}
}

func TestParseInlineLists(t *testing.T) {
	input := `---
title: Inline
labels: [bug, "help wanted"]
assignees: []
---
body
`

	doc, err := ParseIssue(input)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc.Labels, []string{"bug", "help wanted"}) {
		t.Fatalf("labels = %#v", doc.Labels)
	}
	if doc.Assignees == nil || len(doc.Assignees) != 0 {
		t.Fatalf("assignees = %#v", doc.Assignees)
	}
	if !doc.HasAssignees {
		t.Fatal("expected HasAssignees")
	}
}

func TestParseWithoutFrontmatter(t *testing.T) {
	doc, err := ParseIssue("just a body\n")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Body != "just a body\n" {
		t.Fatalf("body = %q", doc.Body)
	}
}

func TestRenderRoundTrip(t *testing.T) {
	doc := &IssueDocument{
		Title:        "Round trip",
		Labels:       []string{"bug"},
		Milestone:    "0.2.0",
		Assignees:    []string{"alice"},
		State:        "open",
		DueDate:      "2026-12-31",
		ForgeRepo:    "owner/repo",
		ForgeIssue:   7,
		Body:         "Body\n",
		HasLabels:    true,
		HasAssignees: true,
	}

	rendered := RenderIssue(doc)
	parsed, err := ParseIssue(rendered)
	if err != nil {
		t.Fatal(err)
	}

	if parsed.Title != doc.Title || parsed.ForgeRepo != doc.ForgeRepo || parsed.ForgeIssue != doc.ForgeIssue {
		t.Fatalf("parsed = %#v", parsed)
	}
	if !reflect.DeepEqual(parsed.Labels, doc.Labels) || !reflect.DeepEqual(parsed.Assignees, doc.Assignees) {
		t.Fatalf("parsed lists = %#v / %#v", parsed.Labels, parsed.Assignees)
	}
	if parsed.Body != "Body\n" {
		t.Fatalf("body = %q", parsed.Body)
	}
}
