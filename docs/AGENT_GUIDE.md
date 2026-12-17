# Using forge as an AI agent

This guide explains how an AI agent should use `forge` to track work in a
repository. It is self-contained: the section between the
`forge-agent-guide:start` and `forge-agent-guide:end` comments can be copied
into a project's `AGENT.md`, or pasted into a section of another document, with
no other forge documentation required.

The fuller reference below the copy-paste section explains the same workflow
in more detail.

## Copy-paste section

Copy the content between the markers below. Adjust heading levels if the
target document uses a different structure.

<!-- forge-agent-guide:start -->
## Project work tracking with forge

`forge` issues are the source of truth for actionable work: tasks, bugs,
priorities, decisions, progress, and agent claims. Long-form design notes,
architecture, examples, and open questions stay in `docs/*.md`. Link the design
document from the issue (`See docs/FEATURE.md`), update the document when the
design changes, and record the decision in an issue comment. Do not duplicate a
full design document in an issue body. If a legacy `TODO.md` exists, migrate
actionable items into issues and move or link long-form design notes into
`docs/*.md`.

### Rules

- Use `--json` for objects and `--jsonl` for lists; human tables are optional.
- Never rely on prompts or editors. Use `--body-file` or stdin for content.
- Use `--dry-run` before risky mutations.
- Reference issues as `123`, `#123`, `owner/repo#123`, or an issue URL.
- Resolve the repository from the git remote; pass `--repo [owner/]repo` or set
  `FORGE_REPO` when outside the repo.
- Claim before starting; release if you abort; close with a summary when done.
- With `--json`, errors are JSON on stderr:
  `{"error":{"message":"...","code":"not_found","status":404}}`
- Exit codes: `0` success, `1` general, `2` usage, `3` auth, `4` not found,
  `5` conflict.

### Safety and git hygiene

- Check `git status` before editing and preserve existing work.
- Do not commit unrelated files, secrets, tokens, or local config. Never echo
  credentials in output.
- Do not push, create tags, release, or deploy unless explicitly asked.
- Treat data deletion, destructive migrations, and history rewrites as
  explicit-permission actions.

### Commits

- Prefer small, focused commits with clear messages.
- Do not amend or rewrite shared history unless asked.

### Definition of done

Before closing an issue:

- Run the relevant tests, checks, and formatters.
- Update design docs and user-facing docs when behavior changes.
- Commit the work and close the issue with the commit reference and a short
  verification summary.
- Comment progress on long-running work rather than leaving the issue silent.

### Find and read work

```sh
forge issue next --json                  # current repo
forge issue next --all-repos --json      # across repos
forge issue list --state open --label agent/ready --json
forge issue list --all-repos --assigned-me --jsonl
forge issue list --all-repos --created-me --quiet
forge issue context <ref> --json         # issue + comments + deps + repo + user
forge issue view <ref> --json --comments
```

Read linked `docs/*.md` files before changing design-heavy areas. Useful list
filters include `--label`, `--exclude-label`, `--milestone`, `--assignee`,
`--author`, `--query`, `--all`, and `--quiet`. `--all-repos` cannot be combined
with an explicit `--repo`.

### Claim, report, and finish

```sh
forge issue claim <ref> --json
forge issue comment <ref> --body-file notes.md --json
forge issue release <ref> --json          # if stopping without closing
forge issue close <ref> --comment "Implemented in <commit>" --json
forge issue reopen <ref> --comment "Follow-up" --json
```

`claim` fails with exit `5` if another user is assigned; use `--force` only
when intentionally taking over. `claim` and `release` accept `--comment` /
`--body-file`. `--dry-run` previews these mutations.

### Create and edit

Search existing issues before creating a new one.

```sh
forge issue create \
  --title "..." --body-file issue.md \
  --label area/backend --milestone 0.1.0 \
  --dedupe-key "unique-key" --json

forge issue edit <ref> \
  --add-label area/backend --remove-label priority/low \
  --body-file issue.md --milestone 0.1.0 --state open --json
```

`create` supports `--assignee`, `--due-date YYYY-MM-DD`, `--dry-run`, and
`--dedupe-key` for idempotent retries. `edit` also supports `--title`,
`--set-label`, `--clear-milestone`, `--add-assignee`, `--remove-assignee`,
`--due-date`, and `--clear-due-date`.

Keep an issue body short:

```markdown
## Summary
Short description of the work.

## Design
See `docs/FEATURE.md`.

## Tasks
- [ ] First step
- [ ] Second step

## Open questions
- [ ] Decision still needed

## Acceptance criteria
- [ ] Behavior is implemented
- [ ] Linked design document is updated
```

### Markdown round-trip

```sh
forge issue export <ref> -o docs/FEATURE.md
forge issue import docs/FEATURE.md --update --json
```

Exported frontmatter includes `title`, `labels`, `milestone`, `assignees`,
`state`, `due_date`, `forge_repo`, and `forge_issue`. `import` creates a new
issue unless `--update` is given; `--dedupe-key` makes creation idempotent.
Use `export --comments` for archival snapshots, not round-trip updates.

### Repo conventions

These conventions assume the shared Go/web repository layout; verify available
recipes with `just --list`.

- After changing API handlers, routes, request/response types, or anything that
  affects the HTTP API, run `just gen`. Read `cmd/internal/main.go` to see what
  generation does; it writes `misc/pyrin.json`, the TypeScript client under
  `web/src/lib/api/`, and Go client(s) under `cmd/*/api/`. Do not edit generated
  files manually; commit regenerated files with the API change.
- Add new numbered SQL migrations under `database/migrations/`; do not edit
  applied migrations.
- For local development, `just` runs the backend and `just web` runs the
  frontend.
- Check work with `just test`, `just web-check`, `just web-build`, and
  `go build ./...`, `go vet ./...`, `go test ./...`. `go test ./...` covers all
  packages, including those outside `just test`.
- Never run `nix build`, `just test-build`, or `just clean`; `just clean` is
  destructive to local state (`work/`, `tmp/`, `result/`).
- Use `config.example.toml` as the config reference; never commit
  `config.toml` or secrets.
- Version bumps use `versionctl` and are user-only. Do not run `versionctl`,
  edit the `version` file, or create release tags unless explicitly asked.

### Labels, milestones, and dependencies

Labels are project-defined. A common structure uses slash-scoped prefixes so
labels stay grouped and easy to filter:

| Prefix | Purpose | Examples |
| --- | --- | --- |
| `type/` | Kind of work | `type/feature`, `type/bug`, `type/design`, `type/chore` |
| `area/` | Codebase or product area | `area/backend`, `area/frontend`, `area/ui`, `area/metadata` |
| `priority/` | Urgency or ordering | `priority/critical`, `priority/high`, `priority/normal`, `priority/low` |
| `status/` | Workflow state | `status/blocked`, `status/needs-decision`, `status/in-progress`, `status/review` |
| `agent/` | Agent coordination | `agent/ready`, `agent/claimed`, `agent/needs-human` |

`forge issue next` defaults to `agent/ready` and skips `status/blocked` and
`agent/needs-human`; `claim` / `release` use `agent/claimed` and
`status/in-progress` when present. Keep those names if built-in automation
should work, or define a different structure for the project.

Create the standard preset or define labels explicitly:

```sh
forge label init --preset watchbook --dry-run   # preview
forge label init --preset watchbook             # create missing labels

forge label create \
  --name "type/feature" --color "#1f883d" \
  --description "New capability" --json
forge label create \
  --name "type/bug" --color "#d73a4a" \
  --description "Defect or regression" --json
forge label create \
  --name "area/backend" --color "#0e8a16" \
  --description "Backend service or API" --json
forge label create \
  --name "priority/high" --color "#d93f0b" \
  --description "Important, do soon" --json
```

Edit or remove labels with `forge label edit <name>` and
`forge label delete <name> --yes`; list them with `forge label list --json`.
Apply labels with `--label` on create or `--add-label` / `--remove-label` /
`--set-label` on edit.

```sh
forge milestone list --state all --json
forge milestone create --title "0.1.0" --due-date 2026-12-31
forge issue dependency add <ref> <dep-ref> # <ref> depends on <dep-ref>
forge issue dependency list <ref>
```

Milestones group releases; dependencies encode ordering. Delete commands need
`--yes` in non-interactive use.
<!-- forge-agent-guide:end -->

## Full reference

### Assumptions and setup

The guide assumes the `forge` CLI is installed and authenticated for the
Forgejo instance that hosts the repository.

Typical setup:

```sh
forge auth status
```

`forge init` and `forge auth login` handle initial configuration and tokens.
Authentication can also be supplied with environment variables when running in
CI or an isolated agent environment.

Useful environment variables:

| Variable | Purpose |
| --- | --- |
| `FORGE_SERVER` | Forgejo server URL |
| `FORGE_TOKEN` | Forgejo API token |
| `FORGE_REPO` | Default repository, as `[owner/]repo` |
| `FORGE_OWNER` | Default repository owner |
| `FORGE_GITHUB_TOKEN` | GitHub token for mirroring commands |

### Repository and issue references

Repository resolution order:

1. `--repo [owner/]repo` on the command line.
2. `FORGE_REPO`.
3. The git remote of the current working directory.
4. An error if no repository can be determined.

Inside a repository, most issue commands can omit `--repo`. Outside a
repository, pass `--repo owner/repo` or use `--owner` together with `--repo`.

Use `--all-repos` on `issue list` and `issue next` to search across accessible
repositories. `--all-repos` cannot be combined with an explicit `--repo`.

Issue references accept:

```text
123
#123
owner/repo#123
https://forgejo.example/owner/repo/issues/123
```

A bare number uses the resolved repository. A cross-repository reference uses
the owner and repository in the reference.

### Hybrid repository workflow

The repository uses a hybrid model:

- **Issues** are the source of truth for actionable work, priorities,
  decisions, progress, blockers, and agent claims.
- **`docs/*.md` files** are the source of truth for long-form design notes,
  architecture, examples, tables, and open questions.

Use an issue for:

- Concrete tasks and bugs.
- Release planning, priorities, and ordering.
- Decisions that change the status of work.
- Progress notes, agent claims, and completion summaries.
- Acceptance criteria and task checklists.

Keep a `docs/*.md` file for:

- Long design explanations and architecture.
- Examples, tables, and reference material.
- Material that benefits from code review and git history.
- Content referenced by multiple issues.

A design-heavy issue should be short and link its document:

```markdown
## Summary

Short description of the work.

## Design

See `docs/FEATURE.md`.

## Tasks

- [ ] First step
- [ ] Second step

## Open questions

- [ ] Decision still needed

## Acceptance criteria

- [ ] Behavior is implemented
- [ ] Linked design document is updated
```

When a decision is made:

1. Record the decision or reasoning in an issue comment.
2. Update the linked design document if the design changed.
3. Keep the issue body focused on the summary, links, tasks, and acceptance
   criteria.
4. Close the issue with a short completion summary when done.

Do not copy a full design document into an issue body. The issue links the
document; the document remains reviewable in git.

Use labels to describe type, area, priority, status, and agent readiness. Use
milestones for releases, dependencies for ordering, and a pinned roadmap or
epic issue to link related work.

### Discovering work

Find the next agent-ready issue:

```sh
forge issue next --json
forge issue next --all-repos --json
```

`issue next` searches open, unassigned issues with the ready label (default
`agent/ready`). It skips issues labeled `status/blocked` and
`agent/needs-human`, then sorts by priority label, milestone due date, and
update time. No result is returned as `null` in JSON mode.

List issues:

```sh
forge issue list --state open --json
forge issue list --all-repos --assigned-me --jsonl
forge issue list --all-repos --created-me --quiet
forge issue list --label agent/ready --label-mode and --json
```

Common filters:

- `--state open|closed|all`
- `--label NAME` and `--exclude-label NAME`
- `--label-mode and|or`
- `--assignee USER`, `--author USER`, `--mentioned USER`
- `--milestone TITLE`
- `--query TEXT`
- `--type issues|pulls|all` (default excludes pull requests)
- `--sort created|updated|comments|due`
- `--direction asc|desc`
- `--since TIME`, `--before TIME`
- `--limit N`, `--page N`, `--all`

For cross-repository searches, user-specific filters use the `-me` variants:
`--assigned-me`, `--created-me`, and `--mentioned-me`.

Output formats:

- Default: human-readable table
- `--json`: JSON array or object
- `--jsonl`: one JSON object per line
- `--quiet`: issue references only, suitable for shell loops

### Reading context

Prefer `issue context` when an agent needs complete Issue context in one call:

```sh
forge issue context 42 --json
forge issue context owner/repo#42 --json
forge issue context 42 --markdown
```

`issue context` returns the issue, all comments, dependencies, repository
metadata, and the current user. For a lighter view:

```sh
forge issue view 42 --json --comments
```

After reading the issue, open the linked `docs/*.md` files before changing a
design-heavy area. The issue is the work item; the document is the design
reference.

### Claiming, reporting, and finishing

Claim before starting:

```sh
forge issue claim 42 --json
```

`claim`:

- Fails with a conflict (exit code `5`) if another user is assigned.
- Assigns the current user.
- Adds `agent/claimed` and `status/in-progress` when those labels exist.
- Supports `--force` to take over an assigned issue.
- Supports `--comment` and `--body-file` for an initial note.

Report progress or decisions:

```sh
forge issue comment 42 --body-file notes.md --json
```

Use `--body` for short comments. Multi-line content should come from a file or
stdin. `--dry-run` shows the request without posting it.

Release an issue if work stops:

```sh
forge issue release 42 --json
```

Release removes the current user from the assignees and removes
`agent/claimed` and `status/in-progress` when present. It also supports
`--comment` and `--body-file`.

Finish by closing with a summary:

```sh
forge issue close 42 --comment "Implemented in abc123" --json
forge issue close 42 --body-file closing-notes.md --json
```

Reopen if needed:

```sh
forge issue reopen 42 --comment "Reopening for follow-up" --json
```

Other workflow commands:

```sh
forge issue assign 42 alice
forge issue unassign 42 alice
forge issue dependency add 42 41
forge issue dependency list 42
forge issue dependency remove 42 41
forge issue pin 42
forge issue unpin 42
forge issue subscribe 42
forge issue unsubscribe 42
```

Use dependencies to encode ordering. For example, `dependency add 42 41` means
issue #42 depends on issue #41.

### Creating and editing issues

Create an issue:

```sh
forge issue create \
  --title "Replace scheduler" \
  --body-file issue.md \
  --label area/backend \
  --label priority/high \
  --milestone 0.1.0 \
  --assignee alice \
  --due-date 2026-12-31 \
  --dedupe-key scheduler-replacement \
  --json
```

Useful create options:

- `--title`, `--body`, `--body-file`, or stdin
- `--editor` only when a human explicitly wants an editor
- `--label`, `--milestone`, `--assignee`
- `--due-date YYYY-MM-DD`
- `--sign` to add the optional `"Created by forge"` footer
- `--dedupe-key KEY` for idempotent creation
- `--dry-run`

`--dedupe-key` searches existing issues for a hidden marker and returns the
existing issue instead of creating a duplicate. This makes retries safe for
agents.

Edit an issue:

```sh
forge issue edit 42 \
  --title "New title" \
  --body-file issue.md \
  --add-label area/backend \
  --remove-label priority/low \
  --milestone 0.1.0 \
  --add-assignee alice \
  --state open \
  --due-date 2026-12-31 \
  --json
```

Edit options include:

- `--title`, `--body`, `--body-file`, `--state open|closed`
- `--add-label`, `--remove-label`, `--set-label`
- `--milestone`, `--clear-milestone`
- `--add-assignee`, `--remove-assignee`
- `--due-date`, `--clear-due-date`
- `--dry-run`

Label add/remove operations are convergent and safe to repeat.

### Markdown import and export

The hybrid workflow can round-trip an issue through a markdown file with YAML
frontmatter:

```markdown
---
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
forge_issue: 42
---

Issue body text goes here.
```

Export an issue:

```sh
forge issue export 42 -o docs/FEATURE.md
forge issue export 42 --comments -o docs/FEATURE.md
```

`export` writes `forge_repo` and `forge_issue` into the frontmatter. Use
`--comments` for archival snapshots; for round-trip updates, export without
comments so discussion does not become part of the issue body.

Import an issue:

```sh
forge issue import docs/FEATURE.md --json
forge issue import docs/FEATURE.md --update --json
forge issue import docs/FEATURE.md --dedupe-key feature-doc --dry-run --json
```

- `import` creates a new issue when no update is requested.
- `--update` updates the issue referenced by `forge_issue`.
- `--dedupe-key` makes creation idempotent.
- `--dry-run` shows the parsed request without mutating anything.

Frontmatter fields:

| Field | Meaning |
| --- | --- |
| `title` | Issue title; required for create |
| `labels` | Label names |
| `milestone` | Milestone title |
| `assignees` | Usernames |
| `state` | `open` or `closed` |
| `due_date` | `YYYY-MM-DD` or RFC3339 |
| `forge_repo` | `[owner/]repo`; defaults to the resolved repository |
| `forge_issue` | Issue number used by `--update` |

The content after the frontmatter becomes the issue body.

### Labels and milestones

List labels:

```sh
forge label list --json
```

Create, edit, and delete labels:

```sh
forge label create --name area/backend --color "#0e8a16" --description "Backend"
forge label edit area/backend --color "#1d76db" --description "Backend service"
forge label delete area/backend --yes --json
```

Create the standard label set:

```sh
forge label init --preset watchbook --dry-run
forge label init --preset watchbook
```

Milestones:

```sh
forge milestone list --state open --json
forge milestone view 0.1.0 --json
forge milestone create --title 0.1.0 --due-date 2026-12-31 --json
forge milestone edit 0.1.0 --due-date 2027-01-15 --json
forge milestone close 0.1.0 --json
forge milestone delete 0.1.0 --yes --json
```

Milestone due dates accept `YYYY-MM-DD` or RFC3339 and are normalized before
being sent to Forgejo.

Destructive delete commands require `--yes` in non-interactive mode.

### Output, errors, and non-interactive behavior

Structured issue, label, and milestone commands support `--json` (the
`issue export` command always emits markdown, and `issue fix` emits plain
text). `issue list`, `issue comments`, and `issue dependency list` also support
`--jsonl` for one JSON object per line.

When `--json` is active, errors are written to stderr as JSON:

```json
{
  "error": {
    "message": "fetching issue: API error (404): ...",
    "code": "not_found",
    "status": 404
  }
}
```

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Success |
| `1` | General failure |
| `2` | Usage or validation error |
| `3` | Authentication or authorization error |
| `4` | Not found |
| `5` | Conflict, such as an issue already claimed by someone else |

Non-interactive rules:

- Commands do not open editors unless `--editor` is explicitly passed.
- Multi-line bodies and comments should use `--body-file` or stdin.
- Delete commands require `--yes` when stdin is not interactive.
- `--dry-run` previews issue, label, and milestone mutations without applying
  them.

### Command reference

| Task | Command |
| --- | --- |
| Find next ready issue | `forge issue next --json` |
| List issues across repos | `forge issue list --all-repos --jsonl` |
| View full issue context | `forge issue context <ref> --json` |
| View issue and comments | `forge issue view <ref> --json --comments` |
| Claim work | `forge issue claim <ref> --json` |
| Report progress | `forge issue comment <ref> --body-file notes.md --json` |
| Release work | `forge issue release <ref> --json` |
| Close work | `forge issue close <ref> --comment "..." --json` |
| Reopen work | `forge issue reopen <ref> --comment "..." --json` |
| Create issue | `forge issue create --title "..." --body-file issue.md --json` |
| Edit issue | `forge issue edit <ref> --add-label ... --body-file issue.md --json` |
| Export markdown | `forge issue export <ref> -o docs/FEATURE.md` |
| Import markdown | `forge issue import docs/FEATURE.md --update --json` |
| List labels | `forge label list --json` |
| Create label set | `forge label init --preset watchbook` |
| List milestones | `forge milestone list --state open --json` |
| Create milestone | `forge milestone create --title 0.1.0 --due-date 2026-12-31` |
| Add dependency | `forge issue dependency add <ref> <dep-ref>` |
| List dependencies | `forge issue dependency list <ref>` |
