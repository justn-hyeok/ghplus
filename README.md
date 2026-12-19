# ghplus

Run GitHub CLI with a different GitHub.com login per checkout. Each command runs with its own account, so two terminals can use different profiles at the same time.

**Actively developed.** See the [latest release](https://github.com/justn-hyeok/ghplus/releases/latest) for downloads and checksums. [Contributions](CONTRIBUTING.md) are welcome.

## Set up with an AI agent

Replace the three placeholders and paste this into your coding agent. The [agent guide](AGENTS.md) covers installation, existing profiles and account verification.

```text
Read https://raw.githubusercontent.com/justn-hyeok/ghplus/main/AGENTS.md
and set up ghplus for <checkout-path> using profile <alias> and GitHub.com
login <username>. Ask before replacing a different binding. Verify the
result with ghplus whoami and ghplus doctor.
```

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

    grep '  ghplus_0.1.0_darwin_arm64.tar.gz$' SHA256SUMS | shasum -a 256 -c -
    tar -xzf ghplus_0.1.0_darwin_arm64.tar.gz
    mkdir -p ~/.local/bin
    install -m 755 ghplus_0.1.0_darwin_arm64/ghplus ~/.local/bin/ghplus

The macOS binaries are not notarized. If your Mac blocks the download, use Homebrew or build from source. You still need Git and an authenticated GitHub CLI account.

### Build from source

Requires macOS or Linux, Git, Go 1.23+ and a recent `gh` that supports `gh auth token --user`. To build from source, run the following commands.

    git clone https://github.com/justn-hyeok/ghplus.git
    cd ghplus
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ghplus .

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

## Manage profiles and checkouts

If you registered `work`, run `ghplus --profile work mine` to list that account’s PRs once, even outside a checkout. Run `ghplus use work` inside a checkout to keep using that profile.

    ghplus profile rename work office
    ghplus profile remove office
    ghplus unbind

Rename and remove operate on local aliases. Rename updates the current checkout if it uses that alias. Remove clears its current binding and leaves GitHub CLI signed in. Other checkouts keep their local records. Run `ghplus use NAME` in each affected checkout to select the intended account. Reusing an alias with a different login requires confirmation there.

Local commands such as `ghplus --help`, `ghplus version`, `ghplus completion`, `ghplus alias list`, `ghplus config list` and `ghplus config get` work without a binding or login.

## Shortcuts

| Command | Result |
| --- | --- |
| `ghplus` | PR status for this repository |
| `ghplus pr 42` | Change size, reviews, checks and merge state |
| `ghplus ci` | Recent workflow runs on this branch |
| `ghplus ci 123456` | Failed step logs. With `--json`, run and job details |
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

Start with the [development guide](CONTRIBUTING.md) or [open an issue](https://github.com/justn-hyeok/ghplus/issues/new/choose). Use [private reporting](SECURITY.md) for security concerns.

[MIT license](LICENSE)
