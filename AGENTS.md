# Set up ghplus for a checkout

Use this guide when the user asks to install or configure ghplus. For changes to ghplus itself, follow [CONTRIBUTING.md](CONTRIBUTING.md). Running the tests needs no real account.

## Identify the target

Get the target checkout, profile alias and GitHub.com login from the user. The alias is a local label such as `work`. The login identifies the GitHub account. Ask for missing or ambiguous values, especially when personal and work accounts coexist. Never infer the intended account from a remote URL, the active login or a shared `.ghplus` file.

Run `git -C "$checkout" rev-parse --show-toplevel` and remember the result. Each linked worktree has its own binding. Setup applies only to the requested checkout.

## Check the tools

1. Check `git --version`, `gh --version` and `gh auth token --help`. GitHub CLI must support `--user`. Never run a command that prints a credential or ask the user to paste one.
2. If `ghplus --help` works, reuse it. Otherwise, on macOS or Linux with Homebrew, run `brew install justn-hyeok/tap/ghplus`. This provides both `ghplus` and `ghp` and may upgrade dependencies. If Homebrew is unavailable, follow [Build from source](https://github.com/justn-hyeok/ghplus#build-from-source) in a separate directory using Go 1.23+. Preserve existing binaries and aliases. Verify `command -v ghplus` and `ghplus --help` before continuing.
3. Check saved logins with `gh auth status --hostname github.com --json hosts --jq '.hosts["github.com"][] | [.login, .state] | @tsv'`. If the requested login is missing or invalid, let the user complete `gh auth login --hostname github.com` or reauthentication, then check again. Never switch the global active account to select a checkout.

## Configure and verify

Use the confirmed values for `checkout`, `alias` and `login` below. Run each step separately and inspect the result.

1. Return to the target with `cd "$checkout"` using the absolute path saved earlier. Stop if the checkout is wrong. Run `ghplus profile list` and `ghplus whoami`. A new checkout may report `no profile selected`. Stop on other errors and explain them.
2. Reuse an alias that already maps to the requested login. If the alias is unused, run `ghplus profile add "$alias" "$login"`. If it belongs to another account, ask for a different alias. Do not remove or rename existing profiles.
3. Run `ghplus --profile "$alias" doctor` to verify the account before changing the checkout. If a different profile is bound, confirm the switch unless the user already requested it. For one command only, use `ghplus --profile "$alias" COMMAND` and skip binding.
4. If a persistent binding is needed, run `ghplus use "$alias"`. Skip this when the confirmed binding already matches. Never write profile files, `.ghplus` or Git ignore rules by hand.
5. Run `ghplus whoami` and `ghplus doctor`. Compare the reported alias and login with the requested pair. Report the checkout, selected account, authentication result and any Git author warning. An author warning can appear even when the command succeeds.

## Working in a configured checkout

For ghplus 0.2.x, start with `ghplus context --local`. Check the confirmed login and checkout before calling `ghplus context --json`. Discover options with `ghplus schema`. When available, `ghplus status --json` combines online context with `gitAuthorStatus`. Preview any requested binding change with `ghplus switch NAME --dry-run --json` and check the target login. Only use `ghplus doctor --fix` for an authorized repair of a renamed alias with the same pinned login. For the reusable [agent skill](internal/agent/SKILL.md), run `ghplus agent install` when the user requests it. The [MCP server](README.md#read-only-mcp-server) offers read-only queries.

When supported by `ghplus schema`, use `ghplus --expect-login LOGIN` for online operations with a confirmed login. See [review and wait](README.md#review-and-wait-source-builds-after-v020) for readiness and workflow results. A ready PR still needs authorization to merge.

Use `ghplus` for GitHub operations and `gh auth` for sign-in management. For structured output, try `ghplus pr 42 --json` or `ghplus ci --json`. If account selection fails, stop instead of retrying with the default `gh` account.

Setup does not authorize publishing, pushing, changing Git identity or editing SSH settings. Git transport and commit authorship are separate from GitHub CLI authentication.
