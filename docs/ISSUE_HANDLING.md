# Issue handling: design and implementation plan

Status: Phase 3 implemented
Last updated: 2026-12-10

## Summary

`forge` should become the primary way to manage work that currently lives in
`TODO.md` and `docs/*.md` files, while remaining comfortable for both humans
and AI agents.

The workflow is hybrid:

- Forgejo issues are the source of truth for actionable work, priorities,
  decisions, and progress.
- Long-form design notes stay in `docs/*.md` inside the repository and are
  linked from issues.
- Issues capture the short summary, task list, acceptance criteria, and
  decision log. Comments capture progress and agent activity.

This document describes the target command surface, the agent contract, and a
phased implementation plan. Flag names and command names are proposals until
implemented.

For the standalone agent-facing guide (including a copy-paste section for
`AGENT.md` and the hybrid issues-plus-docs workflow), see
`docs/AGENT_GUIDE.md`.

## Implementation status

Phase 1 is implemented:

- [x] Full issue, label, milestone, and comment types
- [x] Issue search, comment, and label client methods
- [x] `owner/repo#123` and issue URL reference parsing
- [x] Persistent `--repo [owner/]repo` and `FORGE_REPO` support
- [x] Shared JSON output and error/exit-code helpers
- [x] `issue edit`, `issue comment`, and `issue comments`
- [x] `--comment` support on `issue close` and `issue reopen`
- [x] Full issue JSON from `issue view`
- [x] Removed body unescaping; the `Created by forge` footer is opt-in
- [x] Client, service, reference parsing, output, and command tests

Phase 2 is implemented:

- [x] `label` and `milestone` command namespaces
- [x] Cross-repo issue search with `--all-repos`
- [x] Full list filters, pagination with `--all`, and PR exclusion
- [x] `assign`, `unassign`, `dependency`, `pin`, `unpin`, `subscribe`, and
  `unsubscribe`
- [x] `label init --preset watchbook`
- [x] Aligned issue tables and repository-aware cross-repo output

Phase 3 is implemented:

- [x] `issue next` with priority, milestone due date, and update ordering
- [x] `issue claim` and `issue release` with assignment, labels, and comments
- [x] `issue context` with issue, comments, dependencies, repository, and user
- [x] Idempotent create with `--dedupe-key`
- [x] `--quiet` and `--jsonl` list output
- [x] `--dry-run` for issue, label, and milestone mutations
- [x] Markdown `issue export` and `issue import` with frontmatter

Not yet implemented: optional batch operations from stdin, the markdown
migration helper, and the documentation cleanup pass.

## Goals

- Replace the routine use of `TODO.md` for task tracking with issues.
- Keep design documentation reviewable and versioned in the repository.
- Make every issue operation scriptable without prompts or hidden formatting.
- Provide complete, stable JSON output, including errors.
- Support the full issue workflow: create, edit, comment, label, milestone,
  assign, depend on, close, reopen, and search.
- Support discovery workflows such as "what should I work on next?" and
  "claim this issue so another agent does not take it".
- Keep the existing `forge issues` commands working during migration.

## Non-goals

- Replacing pull request handling in this phase.
- Reimplementing the Forgejo web UI.
- Time tracking, reactions, attachments, and notifications in the first pass.
- A background sync daemon. Import/export remains explicit if added.

## Workflow model

### Issues versus docs

Use an issue for:

- Concrete tasks and bugs.
- Prioritization and release planning.
- Decisions that change the status of work.
- Progress notes and completion summaries.
- Agent claims and handoffs.

Keep a `docs/*.md` file for:

- Long design explanations.
- Tables, examples, and architecture notes.
- Material that benefits from code review and git history.
- Content that is referenced from multiple issues.

An issue for a design-heavy task should look like this:

```markdown
## Summary

Daily airing refresh and an Upcoming view.

## Design

See `docs/AIRING_AND_REFRESH.md`.

## Tasks

- [ ] Add `airing-refresh` scheduled task
- [ ] Add Upcoming view
- [ ] Document behavior

## Open questions

- [ ] Include upcoming series without episodes?
- [ ] Default interval?

## Acceptance criteria

- [ ] Airing schedules stay fresh for unfollowed series
- [ ] Upcoming view covers all airing series
```

When a decision is made, add a comment and update the linked document if the
design changed. Do not duplicate the whole design note in the issue body.

### Structure of work

Forgejo does not have native sub-issues. Use these patterns instead:

- **Epic / roadmap issue**: a pinned issue containing links to related work.
- **Task issue**: one issue per actionable change.
- **Dependencies**: use Forgejo issue dependencies for ordering.
- **Milestone**: one per release, for example `0.1.0`.
- **Labels**: area, type, priority, status, and agent readiness.

Example roadmap issue:

```markdown
# Watchbook 0.1.0

## Release checklist

- [ ] Update README status list
- [ ] Add Docker/install documentation
- [ ] Run fresh-install smoke test
- [ ] Build from tag and verify startup

## Work

- [ ] #12 Replace in-memory cron scheduler
- [ ] #13 Daily airing refresh
- [ ] #14 Upcoming view
```

Use dependency commands rather than relying on checklist order alone.

## Current implementation gaps

The current issue path is much smaller than the README suggests.

- `forge issues` only has `list`, `view`, `create`, `close`, `reopen`, and
  `fix`.
- The Forgejo client has no comment methods.
- `EditIssueRequest` only supports `state` and `body`. Title, labels,
  assignees, milestone, and due date cannot be edited.
- `list --json` omits author, body, labels, milestone, assignees, and update
  time.
- `view --json` dumps the client struct, which is missing most fields.
- `create --json`, `close --json`, and `reopen --json` return different
  subsets.
- `--body` unescapes `\n`, `\t`, and `\\`, which can corrupt markdown and code
  examples.
- `create` always appends `_Created by forge_`.
- `--repo` is treated as a repo name, not `[owner/]repo`.
- There is no cross-repo search, pagination helper, PR exclusion, label
  management, milestone management, or dependency support.
- Errors are printed with `pretty.Println(err)`, so there is no
  machine-readable error contract.
- The `repo` flag variable is shared across several commands and defaults are
  resolved in `resolveConfig` from the executing command.

## Command surface

### Naming and compatibility

Make `forge issue` the canonical namespace.

```text
Aliases: issue, issues, i
```

`forge issues` must keep working. Existing scripts should not break.

### Repository and reference resolution

All issue commands should accept a repository reference:

```text
-r, --repo [OWNER/]REPO
```

Resolution order:

1. Explicit `--repo`.
2. `FORGE_REPO`.
3. Git remote detection.
4. Error.

All commands that take an issue should accept a reference:

```text
123
#123
owner/repo#123
https://forgejo.example/owner/repo/issues/123
```

A bare number uses the resolved repository. A cross-repo reference is resolved
from the reference itself.

### Read commands

```text
forge issue list [QUERY]

  -r, --repo [OWNER/]REPO      repeatable
  --all-repos                  search across accessible repositories
  -s, --state open|closed|all
  -q, --query TEXT             title/body search
  -l, --label NAME             repeatable
  --label-mode and|or
  --exclude-label NAME         repeatable
  -m, --milestone TITLE
  -a, --assignee USER
  --author USER
  --mentioned USER
  --type issue|pull|all        default: issue
  --sort created|updated|comments|due
  --direction asc|desc
  --since DATE
  --before DATE
  --limit 30
  --page 1
  --all                        fetch every page
  --json
  --quiet                      print refs/IDs only
```

```text
forge issue view REF

  --comments                   include comments
  --timeline                   include comments and events
  --json
  --markdown                   print a markdown packet
  --body-only                  print only the body
  --web                        open in the browser
```

`view --json` should return the full issue, not the raw API struct. Include:

- repository full name
- number
- title
- body
- state
- author
- labels
- milestone
- assignees
- created and updated timestamps
- closed timestamp
- due date
- comment count
- URL

### Write commands

```text
forge issue create

  --from-file FILE             markdown with optional frontmatter
  -t, --title TITLE
  -b, --body BODY
  --body-file FILE
  -                            read body from stdin
  --template NAME
  -l, --label NAME             repeatable
  -m, --milestone TITLE
  -a, --assignee USER          repeatable
  --due-date DATE
  --dedupe-key KEY             idempotent create
  --sign                       add the "Created by forge" footer
  --dry-run
  --json
```

```text
forge issue edit REF

  --title TITLE
  --body BODY
  --body-file FILE
  --add-label NAME             repeatable
  --remove-label NAME          repeatable
  --set-label NAME             repeatable; replaces all labels
  --milestone TITLE
  --clear-milestone
  --add-assignee USER          repeatable
  --remove-assignee USER       repeatable
  --state open|closed
  --due-date DATE
  --clear-due-date
  --dry-run
  --json
```

```text
forge issue comment REF

  -b, --body BODY
  --body-file FILE
  -                            read body from stdin
  --editor                     only when explicitly requested
  --json
```

```text
forge issue comments REF

  --json
```

```text
forge issue close REF
  --comment TEXT | --body-file FILE
  --json

forge issue reopen REF
  --comment TEXT | --body-file FILE
  --json
```

```text
forge issue assign REF USER...
forge issue unassign REF USER...

forge issue dependency add REF OTHER_REF
forge issue dependency remove REF OTHER_REF
forge issue dependency list REF

forge issue pin REF
forge issue unpin REF

forge issue subscribe REF
forge issue unsubscribe REF
```

### Metadata commands

```text
forge label list
forge label create
forge label edit NAME
forge label delete NAME
forge label init --preset watchbook

forge milestone list
forge milestone create
forge milestone edit TITLE
forge milestone close TITLE
forge milestone delete TITLE
```

`forge label init` should be idempotent and create missing labels by name.

### Agent-oriented commands

```text
forge issue next

  Search open, unassigned, agent-ready issues.
  Sort by priority label, then milestone due date, then updated time.
  --repo and --all-repos supported.
  --json
```

```text
forge issue claim REF

  Fail if the issue is assigned to someone else, unless --force.
  Assign the current user.
  Add status/in-progress and agent/claimed labels.
  Add an optional comment with --comment.
  --json
```

```text
forge issue release REF

  Remove the current user's assignment.
  Remove agent/claimed and status/in-progress.
  --json
```

```text
forge issue context REF

  One call for agents: issue, comments, dependencies, labels, milestone,
  repository metadata, and the current user.
  --json
  --markdown
```

```text
forge issue export REF

  Emit markdown with frontmatter.
  --comments
```

```text
forge issue import FILE

  Create an issue from markdown with frontmatter.
  --update                     update an issue referenced by the frontmatter
  --dedupe-key KEY
  --dry-run
  --json
```

Frontmatter format:

```yaml
---
title: Replace in-memory cron scheduler
labels:
  - area/backend
  - priority/high
  - type/design
milestone: 0.1.0
assignees:
  - nanoteck137
forge_repo: nanoteck137/watchbook
forge_issue: 12
---
```

`forge_issue` is used by `import --update` and written by `export`.

## Agent contract

The following rules apply to all issue commands.

### Output

- `--json` is available everywhere.
- `--json` output is a single JSON document on stdout.
- Lists may use JSON Lines with `--jsonl` for streaming use cases.
- `--quiet` prints only issue references or IDs.
- Human output is never required for an agent workflow.

### Errors

When `--json` is set, errors are JSON on stderr:

```json
{
  "error": {
    "message": "issue not found",
    "status": 404,
    "code": "not_found"
  }
}
```

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | success |
| 1 | general failure |
| 2 | usage or validation error |
| 3 | authentication or authorization error |
| 4 | not found |
| 5 | conflict, for example claim race |

`main` should print a plain error to stderr instead of `pretty.Println`.

### Interactivity

- Never prompt when stdin or stdout is not a TTY.
- Never open an editor unless `--editor` is passed.
- `create` without a title and body should fail in non-interactive mode.
- Confirmation prompts are only for destructive commands, and `--yes`
  bypasses them.

### Body input

Remove the current `\n`, `\t`, and `\\` unescaping from `--body`.

Allow these sources, in order:

1. `--body`
2. `--body-file`
3. stdin, when piped
4. `--editor`, when explicitly requested
5. `--from-file`

No automatic footer. Use `--sign` if the footer is wanted.

### Idempotency

`--dedupe-key KEY` appends a hidden marker and checks for an existing issue
with the same marker before creating:

```html
<!-- forge:key=KEY -->
```

If found, return the existing issue with exit code 0. This makes retries safe
for agents.

### Mutations

- All mutations support `--dry-run`, which prints the request that would be
  sent.
- Label operations are convergent: `--add-label` and `--remove-label` are
  safe to repeat.
- `claim` is optimistic: fetch, check assignment, assign, then re-fetch. Fail
  on conflict unless `--force`.

## Forgejo API mapping

| Capability | Endpoint |
| --- | --- |
| List repo issues | `GET /repos/{owner}/{repo}/issues` |
| Search across repos | `GET /repos/issues/search` |
| Get issue | `GET /repos/{owner}/{repo}/issues/{index}` |
| Create issue | `POST /repos/{owner}/{repo}/issues` |
| Edit issue | `PATCH /repos/{owner}/{repo}/issues/{index}` |
| Delete issue | `DELETE /repos/{owner}/{repo}/issues/{index}` |
| List/add comments | `GET/POST /repos/{owner}/{repo}/issues/{index}/comments` |
| Edit/delete comment | `PATCH/DELETE /repos/{owner}/{repo}/issues/comments/{id}` |
| Replace labels | `PUT /repos/{owner}/{repo}/issues/{index}/labels` |
| Add label | `POST /repos/{owner}/{repo}/issues/{index}/labels` |
| Remove label | `DELETE /repos/{owner}/{repo}/issues/{index}/labels/{identifier}` |
| Dependencies | `GET/POST/DELETE /repos/{owner}/{repo}/issues/{index}/dependencies` |
| Blocks | `GET/POST/DELETE /repos/{owner}/{repo}/issues/{index}/blocks` |
| Pin | `POST/DELETE /repos/{owner}/{repo}/issues/{index}/pin` |
| Subscriptions | `GET/PUT/DELETE .../issues/{index}/subscriptions/...` |
| Timeline | `GET /repos/{owner}/{repo}/issues/{index}/timeline` |
| Labels | `/repos/{owner}/{repo}/labels` |
| Milestones | `/repos/{owner}/{repo}/milestones` |
| Issue templates | `GET /repos/{owner}/{repo}/issue_templates` |
| Issue config | `GET /repos/{owner}/{repo}/issue_config` |

Note: the repository issue list normally includes pull requests. Default to
`type=issues` in the client or filter out entries with `pull_request` set.

## Data model changes

Extend `forgejo.Issue`:

```go
type Issue struct {
    ID          int64      `json:"id"`
    Number      int        `json:"number"`
    Title       string     `json:"title"`
    Body        string     `json:"body"`
    State       string     `json:"state"`
    User        User       `json:"user"`
    Labels      []Label    `json:"labels"`
    Milestone   *Milestone `json:"milestone"`
    Assignees   []User     `json:"assignees"`
    Comments    int        `json:"comments"`
    IsLocked    bool       `json:"is_locked"`
    DueDate     string     `json:"due_date"`
    HTMLURL     string     `json:"html_url"`
    Created     string     `json:"created_at"`
    Updated     string     `json:"updated_at"`
    Closed      string     `json:"closed_at"`
    PullRequest *struct{}  `json:"pull_request,omitempty"`
    Repository  *Repository `json:"repository,omitempty"`
}
```

Add:

```go
type Comment struct {
    ID      int64  `json:"id"`
    Body    string `json:"body"`
    User    User   `json:"user"`
    HTMLURL string `json:"html_url"`
    Created string `json:"created_at"`
    Updated string `json:"updated_at"`
}
```

Add search options:

```go
type SearchIssuesOptions struct {
    State     string
    Labels    []string
    Milestone string
    Assignee  string
    Author    string
    Mentioned string
    Type      string
    Query     string
    Sort      string
    Direction string
    Since     string
    Before    string
    Limit     int
    Page      int
}
```

The service layer should expose functions that take a single input struct, as
it already does, and should avoid resolving labels twice per operation.

## Implementation phases

### Phase 1: Foundation and core CRUD

- Extend `forgejo` types and add comment, search, label, and assignee methods.
- Add repository and issue reference parsing.
- Add a shared output and error package.
- Add persistent `--repo` handling and `FORGE_REPO`.
- Add `issue edit`, `issue comment`, `issue comments`.
- Add `--comment` to `close` and `reopen`.
- Return full issue data from `view --json`.
- Remove body unescaping and make the footer opt-in.
- Add tests for the client and core commands.

### Phase 2: Metadata and list parity

- Add `label` and `milestone` command namespaces.
- Add full list filters, cross-repo search, pagination, and PR exclusion.
- Add `assign`, `unassign`, `dependency`, `pin`, and `subscribe`.
- Improve human table output.
- Add `label init --preset watchbook`.

### Phase 3: Agent workflow

- Add `next`, `claim`, `release`, and `context`.
- Add `--dry-run`, `--dedupe-key`, `--quiet`, and `--jsonl`.
- Add `export` and `import` with frontmatter.
- Add optional batch operations from stdin.

### Phase 4: Migration support

- Add `forge issue migrate TODO.md --dry-run`.
- Import checklist items and headings as issues, with links back to docs.
- Provide a one-off migration recipe for `~/projects/watchbook`.
- Add an epic/roadmap issue template.

### Phase 5: Documentation

- Rewrite the issue sections of `README.md` to match the implemented commands.
- Document JSON schemas, exit codes, and the label taxonomy.
- Add examples for the agent loop.

## Proposed file layout

```text
cmd/forge/
  issue.go              namespace, aliases, shared flags
  issue_list.go
  issue_view.go
  issue_create.go
  issue_edit.go
  issue_comment.go
  issue_state.go        close, reopen
  issue_assign.go
  issue_dependency.go
  issue_agent.go        next, claim, release, context
  issue_import.go       import, export, migrate
  label.go
  milestone.go
  ref.go                repo and issue reference parsing
  output.go             JSON, table, errors, exit codes

forgejo/
  forgejo.go            existing client and types
  issues.go             issue, comment, label, milestone methods
  search.go             cross-repo issue search

service/
  issues.go             orchestration and validation

docs/
  ISSUE_HANDLING.md     this document
```

## Label taxonomy

Suggested preset for watchbook:

```text
type/feature      type/bug        type/design
type/chore        type/research

area/backend      area/frontend   area/ui
area/metadata     area/downloads  area/tracking
area/import       area/infra

priority/critical priority/high
priority/normal   priority/low

status/blocked    status/needs-decision
status/in-progress status/review

agent/ready       agent/claimed   agent/needs-human
```

`agent/ready` means the issue is specified enough for an agent to start.
`agent/needs-human` means a human decision is required. `agent/claimed` is
managed by `forge issue claim` and `release`.

## Migrating watchbook

Hybrid migration:

1. Create labels with `forge label init --preset watchbook`.
2. Create milestones for active releases.
3. Create one pinned roadmap issue per release or major theme.
4. Create one issue per `TODO.md` checklist item.
5. Link design issues to their `docs/*.md` file.
6. Add dependencies for the existing "Suggested order".
7. Keep `TODO.md` temporarily, then replace it with the pinned roadmap issue
   once the migration is verified.
8. Keep `docs/*.md` as the canonical long-form design notes.

The `Implemented recently` section is replaced by closed issues and closed
milestones. No separate changelog issue is needed.

## Testing plan

- Client tests with `httptest` covering every endpoint wrapper.
- Command tests that execute cobra commands and compare JSON output.
- Golden tests for error JSON and exit codes.
- Tests for reference parsing: bare numbers, `#123`, `owner/repo#123`, URLs.
- Tests for idempotent create and claim conflicts.
- A manual smoke test against the real Forgejo instance.

## Open questions

- Should `--body` keep the current escape behavior for compatibility, or should
  it be removed immediately? Recommendation: remove it; stdin and
  `--body-file` are safer.
- Should `issue create` create missing labels automatically? Recommendation:
  no. Use `label init` or `label create` explicitly.
- Should `claim` use a lease comment with a timestamp, or only assignment and
  labels? Recommendation: start with assignment and labels, add leases only if
  conflicts appear in practice.
- Should `docs/*.md` links be validated by the CLI? Recommendation: add a
  `forge issue linkcheck` later, not in the first pass.
- Should the canonical namespace be `forge issue` with `issues` as an alias, or
  keep `issues` as canonical? Recommendation: `issue` canonical, both work.
