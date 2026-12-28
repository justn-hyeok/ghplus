<p align="center">
  <a href="docs/assets/brand/ghplus.svg"><img src="docs/assets/brand/banner.svg" width="100%" alt="gh+ · ghplus"></a>
</p>

<h1 align="center">Two GitHub accounts. One terminal.</h1>

<p align="center"><b>ghplus</b> is a GitHub CLI wrapper that extends <code>gh</code> with per-repo profiles and shortcuts for pull requests and CI. Use multiple GitHub accounts side by side, even in separate worktrees of the same repo.</p>

<p align="center">
  <a href="https://github.com/justn-hyeok/ghplus/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/justn-hyeok/ghplus?color=9065d4"></a>
  <a href="https://github.com/justn-hyeok/ghplus/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/justn-hyeok/ghplus/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/github/license/justn-hyeok/ghplus?color=77a849"></a>
</p>

<p align="center"><a href="https://justn-hyeok.github.io/ghplus/#demo">Live demo</a> · <a href="https://github.com/justn-hyeok/ghplus/blob/main/docs/assets/demos/ghplus.mp4">15s demo (MP4)</a> · <a href="#managing-multiple-github-accounts">Compare</a> · <a href="#install">Install</a> · <a href="#first-checkout">Quick start</a> · <a href="#agent-workflows">AI agents</a> · <a href="docs/en/guide.md">Docs</a> · <a href="README.ko.md">한국어</a></p>

[![After cd ../api, ghp whoami changes from personal (alice) to work (alice-dev).](docs/assets/demos/profiles.gif)](https://github.com/justn-hyeok/ghplus/blob/main/docs/assets/demos/ghplus.mp4)

[Multiple GitHub accounts](https://justn-hyeok.github.io/ghplus/github-cli-multiple-accounts/) · [PR merge checks](https://justn-hyeok.github.io/ghplus/github-pr-merge-checks/) · [GitHub Actions failed logs](https://justn-hyeok.github.io/ghplus/github-actions-failed-logs/)

## Install

```sh
brew install justn-hyeok/tap/ghplus
```

Install ghplus alongside `gh`. It calls your existing GitHub CLI, so there’s no `gh extension install` step.

Homebrew installs both `ghplus` and its shortcut `ghp`. Already signed in with `gh`? Skip straight to setup. Otherwise, run `gh auth login` first.

[macOS and Linux binaries](https://github.com/justn-hyeok/ghplus/releases/latest) · [Verify a download](docs/en/guide.md#download-a-binary) · [Build from source](#build-from-source)

## First checkout

If `ghp profile list` is empty, start with `ghp profile add NAME LOGIN`. Replace `alice` with a GitHub.com login saved in `gh`. Run these commands in your personal repo.

```sh
ghp profile add personal alice
ghp use personal
ghp whoami
```

If you omit the login, `profile add` uses the active account. Now open your work repo and replace `alice-dev` with your second saved login.

```sh
ghp profile add work alice-dev
ghp use work
ghp doctor
```

Keep both terminals open. Run `ghp pr list` in either one. Each uses its own login without `gh auth switch`. Linked worktrees can use different accounts too.

> [!TIP]
> Have several logins? Preview `ghp profile import --dry-run`, then use `ghp profile import` to register them by login name. [Manage profiles](docs/en/guide.md#manage-profiles-and-checkouts)

### Automatic account selection

Run `ghp profile route acme work` once to use work in new acme clones. Make an exception with `ghp profile route acme/sandbox personal`. Explicit selections take priority. [Inspect or remove rules](docs/en/guide.md#defaults-by-owner-and-repository)

## Catch the wrong account before posting

Suppose you meant to use `alice` but your terminal is still in the work repo. Add a login check to the command.

```console
$ ghp --expect-login alice whoami --json
{"error":{"code":"LOGIN_MISMATCH","message":"GitHub login mismatch","retryable":false}}
```

Use the same guard on writes, for example `ghp --expect-login alice issue create`. If the login differs, ghplus stops before creating the issue.

GitHub CLI keeps your credentials. ghplus stores aliases and login names locally. Git author identity, SSH and `git push` use separate settings. [How account selection works](docs/en/guide.md#scope)

## Managing multiple GitHub accounts

If you keep work and personal terminals open side by side, what happens when you switch accounts in one of them?

| Tool | How it selects an account | Credentials |
|---|---|---|
| [`gh auth switch`](https://cli.github.com/manual/gh_auth_switch) | Changes the active account for a host across shells sharing the same config | GitHub CLI login store |
| [gh-profile](https://github.com/gabe565/gh-profile) | `gh profile switch` supports `--local-dir` | Its docs note no secure storage support. No longer maintained |
| [gh-multi-account](https://github.com/matthew-cline/gh-multi-account) | Matches an environment override or the remote host, owner and repo | `tokens.conf` or environment variables |
| **ghplus** | `ghp use` binds each checkout independently, even two worktrees of the same repo | Reuses saved `gh` logins without a separate token file |

The selection applies to `ghp` commands. It leaves the active `gh` account, Git commit author and SSH keys alone.

## Shortcuts

Keep your usual `gh` commands. Change `gh pr list` to `ghp pr list` to use this checkout’s account. Then run `ghp ready 42` to check whether reviews or CI are blocking the merge.

| You want to know… | Run |
| --- | --- |
| Which account will this repo use? | `ghp whoami` |
| Does my Git author match? | `ghp doctor` |
| What changed in this PR? | `ghp pr 42 --review` |
| What's blocking a merge? | `ghp ready 42` |
| How did all Actions runs for this commit go? | `ghp ci --head` |
| Which CI steps failed? | `ghp ci 123456 --summary` |
| Where are my open PRs? | `ghp mine` |

Other commands pass through to `gh`. Use `ghp -- pr status` for the original command or `ghp --profile work mine` for a one-off profile. [All shortcuts](docs/en/guide.md#shortcuts)

## Agent workflows

### How much output reaches the agent?

Synthetic inputs with 10 PR checks or 10 CI jobs, one failure each. Counts compare default ghplus JSON with the shorter view using `o200k_base`.

| Command | Output tokens | gh processes |
|---|---:|---:|
| `ghp pr 42 --compact` | 261 → 49 | 2 → 2 |
| `ghp ci 7 --summary` | 457 → 48 | 3 → 4 |

Compact drops individual checks and reviews. CI omits successful jobs and fetches failed logs once more. [Reproduce the benchmark and see all sizes](https://github.com/justn-hyeok/ghplus/blob/v0.4.0/docs/benchmarks.md).

### Review and wait

```sh
ghp status --json                               # Account, Git author, PR and CI
ghp ready 42                                    # ready, blocked or unknown
ghp ci 123456 --wait --timeout 1800 --summary   # One JSON result within 30 minutes, or exit 124
```

`ready` never merges. A missing check or review decision cannot produce `ready: true`. For CI, read `conclusion` even when the command exits successfully. Exit code 124 means the run did not finish within `--timeout` seconds.

See [PR readiness, review limits and CI waiting](docs/en/guide.md#review-and-wait) for the full output contract.

### Set up with an AI agent

<details>
<summary>Copy a setup prompt for your coding agent</summary>

Replace the three placeholders and paste this into your coding agent. The [agent guide](AGENTS.md) covers installation, existing profiles and account verification.

```text
Read https://raw.githubusercontent.com/justn-hyeok/ghplus/main/AGENTS.md
and set up ghplus for <checkout-path> using profile <alias> and GitHub.com
login <username>. Ask before replacing a different binding. Verify the
result with ghplus whoami and ghplus doctor.
```

</details>

Already configured? Run `ghp agent install` for the [agent skill](internal/agent/SKILL.md), or `ghp schema` to discover the available commands.

### Read-only MCP server

Start `ghp mcp` in the checkout for read-only queries over stdio. [Client configuration and tools](docs/en/guide.md#read-only-mcp-server) · [JSON errors](docs/en/guide.md#json-and-errors)

## Build from source

Requires macOS or Linux, Git, Go 1.23+ and a recent `gh` that supports `gh auth token --user`. To build from source, run the following commands.

    git clone https://github.com/justn-hyeok/ghplus.git
    cd ghplus
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ghplus ./cmd/ghplus

Put `~/.local/bin` on your `PATH`. For the optional short command, run `ln -s ghplus ~/.local/bin/ghp` if the name is available.

## Contribute

ghplus is actively developed. [Run the tests](CONTRIBUTING.md#run-locally), [report a bug](https://github.com/justn-hyeok/ghplus/issues/new/choose) or [report a security issue privately](SECURITY.md).

[Upgrade](docs/en/guide.md#homebrew) · [Uninstall](docs/en/guide.md#uninstall) · [MIT license](LICENSE)
