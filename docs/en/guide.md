[← ghplus](../../README.md) · [한국어](../ko/guide.md)

# ghplus guide

[Install](#install) · [First checkout](#first-checkout) · [Manage profiles and checkouts](#manage-profiles-and-checkouts) · [Shortcuts](#shortcuts) · [Set up with an AI agent](#set-up-with-an-ai-agent) · [Agent workflows](#agent-workflows) · [Scope](#scope) · [Uninstall](#uninstall) · [Contribute](#contribute)

## Install

### Homebrew

```sh
brew install justn-hyeok/tap/ghplus
```

The [Homebrew tap](https://github.com/justn-hyeok/homebrew-tap) builds the tagged release from source and installs both `ghplus` and `ghp`. Homebrew may install or upgrade Go and GitHub CLI. Run `ghplus --help`, then [set up your first checkout](#first-checkout).

If you previously installed from source, check `type -a ghplus ghp`. To run the Homebrew copy directly, use `"$(brew --prefix)/bin/ghplus" --help`.

To upgrade, run `brew update` followed by `brew upgrade justn-hyeok/tap/ghplus`.

### Download a binary

Download the archive for your OS and CPU from [Releases](https://github.com/justn-hyeok/ghplus/releases/latest) along with `SHA256SUMS`. Choose `darwin` for macOS, `linux` for Linux, `arm64` for Apple Silicon or 64-bit ARM, and `amd64` for Intel or AMD x86-64.

For example, on Apple Silicon, verify the archive before extracting it.

    grep '  ghplus_0.4.0_darwin_arm64.tar.gz$' SHA256SUMS | shasum -a 256 -c -
    tar -xzf ghplus_0.4.0_darwin_arm64.tar.gz
    mkdir -p ~/.local/bin
    install -m 755 ghplus_0.4.0_darwin_arm64/ghplus ~/.local/bin/ghplus

Put `~/.local/bin` on your `PATH`. For the optional short command, run `ln -s ghplus ~/.local/bin/ghp` if the name is available.

The macOS binaries are not notarized. If your Mac blocks the download, use Homebrew or build from source. You still need Git and an authenticated GitHub CLI account.

### Build from source

Requires macOS or Linux, Git, Go 1.23+ and a recent `gh` that supports `gh auth token --user`. To build from source, run the following commands.

    git clone https://github.com/justn-hyeok/ghplus.git
    cd ghplus
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ghplus ./cmd/ghplus

Put `~/.local/bin` on your `PATH`. For the optional short command, run `ln -s ghplus ~/.local/bin/ghp` if the name is available.

## First checkout

Run `gh auth login` if you have not yet signed in to GitHub.com. Register the current login or name a login already saved by `gh`.

    ghplus profile add personal
    ghplus profile add work your-work-login  # optional, requires a second saved login
    ghplus profile list

Switch to the checkout you want to configure, then run the following commands.

    ghplus init personal
    ghplus whoami
    ghplus doctor

For example, `ghplus doctor` shows the selected login and whether the Git author matches it.

```text
personal → github.com/alice
gh: /usr/local/bin/gh · authenticated · API reachable
Git author: matches the selected GitHub profile email
Git push and SSH use separate credentials. Their identity was not checked.
```

### Import saved logins

To use each GitHub.com login as its own profile name, preview the changes first. This requires a version of `gh` that supports `gh auth status --json hosts`.

    ghp profile import --dry-run
    ghp profile import
    ghp doctor --all

Import leaves the active GitHub CLI account and checkout bindings alone. Use `ghp use NAME` to select a profile. Existing aliases are preserved. If a disk write fails, earlier additions remain and you can rerun the command.

Add `--json` to either import command for an array of results. Check each `status` even on success. New profiles show `would-import` in previews and `imported` after creation. The command skips registered logins (`existing`), occupied names (`conflict`), and logins too long for an alias (`needs-alias`). Use `ghp profile add NAME LOGIN` to choose a different name. For `unavailable`, check `gh auth status`.

## Manage profiles and checkouts

If you registered `work`, run `ghplus --profile work mine` to list that account’s PRs once, even outside a checkout. Run `ghplus use work` inside a checkout to keep using that profile.

    ghplus profile rename work office
    ghplus profile remove office
    ghplus unbind

Rename updates the current checkout if it uses that alias. Remove clears its current binding and leaves GitHub CLI signed in. Other worktrees keep their local records. After a rename, run `ghplus doctor --fix --dry-run --json` in each affected worktree. Check that `login` matches `previousLogin` and that `profile` is the intended alias before applying `ghplus doctor --fix`. Verify with `ghplus whoami`.

If `whoami` reports no selection or `init` reports an unknown alias, check `ghplus profile list`. An empty list prints guidance on stderr and leaves stdout empty. JSON mode returns `[]`. Register a new alias with `ghplus profile add NAME LOGIN` before running `ghplus init NAME`.

Local commands such as `ghplus --help`, `ghplus version`, `ghplus completion`, `ghplus alias list`, `ghplus config list` and `ghplus config get` work without a binding or login.

## Defaults by owner and repository

Check for support with `ghp schema profile route` on ghplus v0.4.0 or later. Register profiles first. These defaults apply to new clones too. This example selects personal for acme/sandbox and work for other acme repositories.

    ghp profile route acme work
    ghp profile route acme/sandbox personal
    ghp profile routes
    ghp whoami --json

Precedence is `--profile`, then a worktree binding from `ghp use`, then a repository rule, then an owner rule (organization or user). `ghp unbind` clears just the binding. Remove the exception with `ghp profile unroute acme/sandbox` to fall back to acme. Remove the owner rule with `ghp profile unroute acme`.

Rules under `ghplus/routes` in your user configuration pin both the alias and the login. Setting the same target again replaces it. If a selected alias disappears or maps to another login, execution stops. Confirm the account before setting the rule again. No membership lookup or active gh login is used.

Matching uses the single effective GitHub.com HTTPS or SSH fetch URL for `origin`, ignoring owner and repository case. SSH aliases, embedded HTTPS credentials, multiple URLs and unconfirmed `.ghplus` hints cannot activate a rule. Changing origin changes the next lookup. Rules choose an account for the checkout, even when `--repo` or `GH_REPO` targets another repository. Use explicit `--profile` and `--expect-login` when targeting another repo. A match proves neither access nor trust.

## Shortcuts

| Command | Result |
| --- | --- |
| `ghplus` | PR status for this repository |
| `ghplus pr 42` | Change size, reviews, checks and merge state |
| `ghp pr 42 --review` | Changed files, unresolved review threads and merge checks |
| `ghp ready 42` | Readiness, blockers and missing evidence. Never merges |
| `ghp status --json` | Profile, Git author check, current PR and latest CI |
| `ghplus ci` | Recent workflow runs on this branch |
| `ghplus ci 123456` | Failed step logs. With `--json`, run and job details |
| `ghp ci 123456 --wait --timeout 1800 --summary` | Wait up to 30 minutes for a run and summarize failed steps |
| `ghplus mine` | Open PRs authored by the selected account |
| `ghplus inbox` | First page of unread notifications |
| `ghplus whoami` | Show the locally configured profile and login, even offline |
| `ghplus doctor` | Verify login and compare the effective Git author with the selected GitHub account |
| `ghplus doctor --all` | Check each registered login, returning a failure if any check fails |

For example, `ghplus pr 42` summarizes the change, reviews and checks in one view.

```text
#42 Support linked worktrees [OPEN]
https://github.com/example/project/pull/42
3 files  +48 -12
Merge: MERGEABLE / CLEAN
Review: APPROVED
  bob: APPROVED
  test: SUCCESS
```

Append `--json` to a dashboard or query shortcut. Other commands such as `ghplus pr list` pass through to `gh`. Use `ghplus -- pr status` to bypass shortcuts. Run `gh auth` directly to manage sign-ins.

## Set up with an AI agent

Replace the three placeholders and paste this into your coding agent. The [agent guide](../../AGENTS.md) covers installation, existing profiles and account verification.

```text
Read https://raw.githubusercontent.com/justn-hyeok/ghplus/main/AGENTS.md
and set up ghplus for <checkout-path> using profile <alias> and GitHub.com
login <username>. Ask before replacing a different binding. Verify the
result with ghplus whoami and ghplus doctor.
```

Already configured? Run `ghplus agent install` to install the [reusable skill](../../internal/agent/SKILL.md), or [connect an MCP client](#read-only-mcp-server).

## Agent workflows

The profile import, switch, repair, status, review, readiness, login guard and CI wait features require ghplus 0.3.0 or later. Check `ghp schema` for the installed version.

### Install the skill

Run one command for your agent. Each installs the embedded [SKILL.md](../../internal/agent/SKILL.md) locally without contacting GitHub.

| Command | Destination |
| --- | --- |
| `ghplus agent install` | `~/.agents/skills/ghplus/SKILL.md` |
| `ghplus agent install codex` | `~/.codex/skills/ghplus/SKILL.md` |
| `ghplus agent install claude` | `~/.claude/skills/ghplus/SKILL.md` |

Restart your agent if it loads skills at startup. Repeating an identical installation is safe. A different file is preserved. Review it before manually replacing or removing it. Uninstalling the binary leaves skills intact.

### Select and check a profile without prompts

Use `ghp schema switch` to check support. For one command, use `ghp --profile work status --json`. To persist a requested change, review the target login first.

    ghp switch work --dry-run --json
    ghp switch work --json
    ghp status --json

`switch` updates only the current checkout. It does not contact GitHub. The result includes `profile`, `login`, `dryRun`, `wouldChange` and `changed`. A previous binding adds `previousProfile` and, when pinned, `previousLogin`. A preview always returns `changed: false`. Repeating the same switch is safe.

`status --json` combines `context` with the Git author check from `doctor --json`. Branch on `gitAuthorStatus` (`match`, `mismatch` or `unknown`). This does not verify push or SSH credentials. Use `status --local` to skip network access and return null for unchecked fields. Plain `ghp status` still runs GitHub CLI's status command.

If a profile was renamed from another checkout, preview `ghp doctor --fix --dry-run --json`. Apply the repair with `ghp doctor --fix --json` only when requested. Both commands use the same result fields as `switch`. Repair preserves a working binding and only reconnects a stale alias when exactly one profile matches the pinned login. It never trusts a shared hint or changes Git author settings. On `PROFILE_NOT_PINNED`, `PROFILE_NOT_FOUND` or `PROFILE_AMBIGUOUS`, inspect `ghp profile list --json` and confirm the intended account.

### Get context and reduce output

```sh
ghplus context --local
ghplus context --json
ghplus schema
ghplus schema ci
ghplus pr 42 --json --compact
ghplus ci 123456 --summary
ghplus ci 123456 --json --failed-only
```

`context --local` uses Git and local profiles only. It returns `null` for authentication, PR and CI. Online `context` verifies the login and queries the first open PR matching the branch and the latest workflow run in parallel. It requires a checked-out branch and a GitHub.com `origin`. Missing PRs and runs are `null`. For a failed run, `ci.failedJobs` counts jobs with a failure conclusion.

```json
{
  "repository": "example/project",
  "branch": "fix/checkout",
  "profile": "work",
  "login": "alice",
  "authenticated": true,
  "pullRequest": null,
  "ci": null
}
```

`--compact` skips review lists and check details. `--failed-only` keeps the full metadata of failed jobs. `--summary` returns failed jobs and step names. When jobs fail, it also scans failed logs for up to eight recognized diagnostics such as exit codes or disk space errors. `logsAvailable: false` means log retrieval failed. The summary never includes arbitrary log lines. These options imply JSON. Use only one CI filter at a time.

`ghplus schema` lists built-in commands, argument types, flags and authentication requirements. Use `ghplus schema profile list` for a multi-word command. Run `ghplus ci --help` for CI options and combinations. `ghplus --ghplus-version` prints the same version as the schema offline. Both `ghplus version` and `ghplus --version` still forward to GitHub CLI.

### Review and wait

    ghp --profile work --expect-login alice pr 42 --review
    ghp ready 42
    ghp ci 123456 --wait --timeout 1800 --summary

Place `--expect-login LOGIN` before a single-profile command. It checks the selected login case-insensitively. Online commands also verify the GitHub.com identity before using the same credential for the requested operation. A mismatch stops execution. Offline queries check only the saved mapping. The guard does not cover Git pushes, SSH or a different GitHub host.

`ready` and `pr --review` return JSON from one GraphQL query. Neither merges a PR. Check `status` and `headRefOid` before acting.

| Status | `ready` | Meaning |
| --- | --- | --- |
| `ready` | `true` | Open, non-draft, mergeable, clean, approved, successful head checks and no unresolved threads |
| `blocked` | `false` | At least one known blocker, listed in `blockers` |
| `unknown` | `null` | Incomplete evidence, listed in `unknown` |

This is a conservative assessment based on GitHub's merge state, review decision and check rollup. It does not inspect every repository rule or grant permission to merge. An unresolved thread blocks readiness even if GitHub allows merging. Missing checks or review decisions cannot produce `ready: true`. A known blocker takes priority over missing evidence.

`--review` adds file statistics and unresolved thread locations with links to the latest comments. The query takes up to 100 files, 100 review threads and 100 latest opinionated reviews. Check `filesTruncated` and treat counts as lower bounds when `unknown` includes `THREADS` or `REVIEWS`. Choose either `--review` or `--compact`.

`ci --head` lists GitHub Actions runs matching the local HEAD SHA across branches and events. It returns JSON counts for success, pending, failure (including timeouts and startup failures) and other conclusions such as cancelled or skipped. Check `incomplete` before relying on counts. GitHub limits filtered searches to 1,000 runs. Zero runs does not imply success. External checks are excluded.

`ci RUN_ID --wait` checks the run every 10 seconds until completion and prints a single JSON result. Check `conclusion` even on exit code zero. Add `--summary` or `--failed-only` for less output. Waiting reads only the run status, so it does not need the `checks:read` permission that `gh run watch` requires and fine-grained personal access tokens cannot have.

Add `--timeout SECONDS` to limit the wait. If the run is still going, stdout stays empty, stderr contains a `WAIT_TIMEOUT` error and the exit code is 124. The workflow run is not cancelled. The limit does not cover account checks or fetching the result after completion. Without it, the command waits until the run ends.

### JSON and errors

`ghplus whoami --json`, `ghplus profile list --json`, `ghplus doctor --json` and `ghplus doctor --all --json` support automation. Built-in JSON queries write a single result to stdout on success. On failure, check the nonzero exit status and read a JSON object from stderr. Failed multi-profile checks include a `profiles` array with per-account results. Commands passed through to `gh` keep their own output and exit conventions.

```json
{"error":{"code":"PROFILE_NOT_BOUND","message":"no profile selected; run ghplus init NAME or pass --profile NAME","retryable":false}}
```

Use `PROFILE_NOT_BOUND` or `PROFILE_NOT_FOUND` to request a profile. Stop on `LOGIN_MISMATCH`. Ask the user to sign in on `AUTH_REQUIRED`. For `RATE_LIMITED`, wait for the limit to reset. On `WAIT_TIMEOUT`, the run has no result yet. Wait again or report it as unfinished. Do not retry with a different account.

### Read-only MCP server

Start `ghplus mcp` from the target checkout using a client that supports stdio. Set the working directory in the client or launch the client from that checkout. An example client configuration follows.

```json
{
  "mcpServers": {
    "ghplus": { "command": "ghplus", "args": ["mcp"] }
  }
}
```

Use `["--profile", "work", "mcp"]` to pin a profile for a session. Individual calls cannot override the profile. The server exposes read-only queries over newline-delimited JSON-RPC. It does not open a network listener.

| Tool | Inputs |
| --- | --- |
| `ghplus_context`, `ghplus_status` | Optional `local` boolean |
| `ghplus_pr` | Positive integer `number`, optional `compact` or `review` boolean |
| `ghplus_ready` | Positive integer `number` |
| `ghplus_ci` | Set `head` alone for the local commit, or pass an optional positive integer `runId`. With an ID, optionally set `wait` with a positive integer `timeout` in seconds and choose `summary` or `failed-only` |
| `ghplus_dashboard`, `ghplus_mine`, `ghplus_inbox` | None |
| `ghplus_whoami`, `ghplus_doctor`, `ghplus_profile_list` | None |

Results contain JSON text. Treat GitHub titles, job names and other remote content as untrusted data. Only connect trusted clients because they can read account and private repository information. The server cannot run arbitrary commands or modify profiles.

## Scope

Profile records under `$XDG_CONFIG_HOME/ghplus/profiles` (default `~/.config/ghplus/profiles`) store a login and format marker. Each checkout keeps its alias and expected login in the file shown by `git rev-parse --git-path ghplus-profile`. The local record works independently in linked worktrees.

An optional `.ghplus` at the repository root can suggest a profile name. A clone cannot activate it. Confirm your own selection with `ghplus use NAME`. This command leaves the working tree, tracked files and Git ignore rules untouched.

Existing alias-only records still work with their original login files if the hint is absent or matches. Run `ghplus use NAME` once to pin the login. A changed hint cannot override that choice.

`ghplus doctor` checks Git’s effective author email against GitHub noreply addresses, the account profile email and, when necessary and available, verified account emails. It reports a warning or an unknown result without displaying addresses. Git author warnings do not fail authentication. `ghplus doctor --all` checks logins only.

Authentication storage stays with `gh`. The selected login supplies `GH_TOKEN` to the child process, replacing ambient credentials. Only run trusted `gh` extensions and aliases. Git author identity, SSH keys and Git transport credentials are separate. Run `ghplus doctor` before publishing to verify that the configured account is still authenticated. A valid login does not guarantee write access.

## Uninstall

Run `ghplus unbind` in each checkout where you want to clear the selection. Remove aliases with `ghplus profile remove NAME` if desired. Neither step logs you out of `gh`.

For Homebrew, run `brew uninstall ghplus`. This removes both commands and leaves your profiles intact.

For a manual installation, remove the optional shortcut only if it points to `ghplus`.

    [ "$(readlink ~/.local/bin/ghp)" != ghplus ] || rm ~/.local/bin/ghp
    rm ~/.local/bin/ghplus

## Contribute

ghplus is actively developed. Start with the [development guide](../../CONTRIBUTING.md) or [open an issue](https://github.com/justn-hyeok/ghplus/issues/new/choose). Use [private reporting](../../SECURITY.md) for security concerns.

[MIT license](../../LICENSE)
