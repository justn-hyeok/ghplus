# ghplus repository structure

Keep the command line thin. Each feature owns its GitHub queries, decisions and unit tests. Adding a PR check should not require editing CI code or changing how a token is selected.

## Target layout

```text
.github/                Issue and PR templates, Actions workflows
cmd/ghplus/             main.go and process-level tests
internal/
  agent/                Command schema, embedded skill and read-only MCP server
  auth/                 Login verification and Git author checks
  ci/                   Workflow runs, jobs, waiting and failure summaries
  cli/                  Argument parsing, dispatch, presentation and integration tests
  gh/                   Isolated GitHub CLI processes and shared query errors
  git/                  Git process and checkout discovery
  pr/                   PR views, reviews and readiness decisions
  profile/              Local aliases and worktree bindings
docs/
  assets/brand/         Logo and banner
  assets/demos/         Terminal recordings
  en/                   English guide
  ko/                   Korean guide
scripts/package.sh      Build and verify release archives
AGENTS.md  CONTRIBUTING.md  LICENSE  README.md  README.ko.md  SECURITY.md  go.mod
```

## Migration checklist

Baseline `234f3c5` has one executable and 1,375 lines of production code in `internal/cli`. Keep the CLI contract stable throughout the migration.

- [x] Extract authentication. Check the expected and actual login before guarded online commands. Never persist credentials.
- [ ] Move PR queries and readiness decisions into `internal/pr`. Missing evidence must never produce a positive readiness result.
- [ ] Move CI queries, waiting and failure summaries into `internal/ci`. Preserve pagination, large IDs and redaction.
- [ ] Move guides, brand assets, demos and packaging. Update both READMEs, cross-links, workflows and archive contents together.
- [ ] Move the executable and its tests to `cmd/ghplus`. Update all source builds and support both the previous and new layouts in the Homebrew tap.
- [ ] Verify the final tree and record evidence below.

## Acceptance checks

- Keep tests beside the code they exercise. Feature packages must not import `internal/cli`.
- Compare help, schema, JSON errors and MCP tools with the baseline. Preserve profile selection and literal forwarding to `gh`.
- Run formatting, vet and race tests. Keep combined statement coverage at 100% on Linux and macOS.
- Build all four archives, check SHA-256 sums and verify internal documentation links after extraction. Exercise `ghplus` and `ghp` without publishing a new release.
