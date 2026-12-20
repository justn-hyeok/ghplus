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
- [x] Move PR queries and readiness decisions into `internal/pr`. Missing evidence must never produce a positive readiness result.
- [x] Move CI queries, waiting and failure summaries into `internal/ci`. Preserve pagination, large IDs and redaction.
- [x] Move guides, brand assets, demos and packaging. Update both READMEs, cross-links, workflows and archive contents together.
- [x] Move the executable and its tests to `cmd/ghplus`. Update all source builds and support both the previous and new layouts in the Homebrew tap.
- [x] Verify the final tree and record evidence below.

## Acceptance checks

- Keep tests beside the code they exercise. Feature packages must not import `internal/cli`.
- Compare help, schema, JSON errors and MCP tools with the baseline. Preserve profile selection and literal forwarding to `gh`.
- Run formatting, vet and race tests. Keep combined statement coverage at 100% on Linux and macOS.
- Build all four archives, check SHA-256 sums and verify internal documentation links after extraction. Exercise `ghplus` and `ghp` without publishing a new release.

## Verification

- Compared the packaged macOS arm64 binary at `97d47dc` with the installed `v0.3.0`. Help, schema, local context, the `LOGIN_MISMATCH` error, the 11 MCP tool definitions and a local status call matched byte for byte. A guarded online status request authenticated successfully.
- `go vet ./...` and shuffled race tests passed on macOS with 100% combined statement coverage. [CI](https://github.com/justn-hyeok/ghplus/actions/workflows/ci.yml) checks every statement on Linux and macOS and runs the Linux amd64 archive.
- All four archives passed SHA-256 verification. Each extracted tree resolved all 95 local documentation links and anchors.
- The [Homebrew formula](https://github.com/justn-hyeok/homebrew-tap/commit/238fb78) selected the root for `v0.3.0` and `./cmd/ghplus` for the new tree. Both builds passed help and schema comparisons through `ghplus` and `ghp` in temporary directories. Homebrew style and the installed version's formula test passed. The release pin is unchanged.
