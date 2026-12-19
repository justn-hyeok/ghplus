# ghplus

Run GitHub CLI with a different GitHub.com login per checkout. Each command runs with its own account, so two terminals can use different profiles at the same time.

**Pre-release · actively developed.** Commands and local profile formats may change. [Contributions](CONTRIBUTING.md) are welcome.

## Install

Requires macOS or Linux, Git, Go 1.23+ and a recent gh with support for gh auth token --user. Install from the source directory with:

    git clone https://github.com/justn-hyeok/ghplus.git
    cd ghplus
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ghplus .

For the optional short command, run `ln -s ghplus ~/.local/bin/ghp` if the name is available.

## First checkout

Put `~/.local/bin` on your PATH. Run `gh auth login` if you have not yet signed in to GitHub.com. Register the current login or name a login already saved by gh.

    ghplus profile add personal
    ghplus profile add work your-work-login  # optional, requires a second saved login
    ghplus profile list

Inside a Git checkout:

    ghplus init personal
    ghplus whoami
    ghplus doctor
    ghplus use work  # only if you registered work
    ghplus --profile personal mine

The override lasts for one command. Use it outside a checkout too. Version, help, completion, alias list, config list and config get work without a binding or login. Other GitHub operations require a binding or an explicit profile.

## Manage profiles and checkouts

    ghplus profile rename work office
    ghplus profile remove office
    ghplus unbind

Rename and remove operate on local aliases. Rename updates the current checkout if it uses that alias. Remove clears its current binding and leaves GitHub CLI signed in. Other checkouts keep their local records. Run `ghplus use NAME` in each affected checkout to select the intended account. Reusing an alias with a different login requires confirmation there.

Use `ghplus unbind` to clear just this checkout. Use `ghplus --profile NAME` for a one-time override.

## Shortcuts

| Command | Result |
| --- | --- |
| ghplus | PR status for this repository |
| ghplus pr 42 | Change size, reviews, checks and merge state |
| ghplus ci | Recent workflow runs on this branch |
| ghplus ci 123456 | Failed step logs. With --json, run and job details |
| ghplus mine | Open PRs authored by the selected account |
| ghplus inbox | First page of unread notifications |
| ghplus whoami | Show the locally configured profile and login, even offline |
| ghplus doctor | Verify login and compare the effective Git author with the selected GitHub account |
| ghplus doctor --all | Check each registered login, returning a failure if any check fails |

Append --json to a dashboard or query shortcut. Other commands pass through, e.g. ghplus pr list. Use ghplus -- pr status to bypass shortcuts. Run gh auth directly to manage sign-ins.

## Scope

Profile records under `$XDG_CONFIG_HOME/ghplus/profiles` (default `~/.config/ghplus/profiles`) store a login and format marker. Each checkout keeps its alias and expected login in the file shown by `git rev-parse --git-path ghplus-profile`. The local record works independently in linked worktrees.

An optional `.ghplus` at the repository root can suggest a profile name. A clone cannot activate it. Confirm your own selection with `ghplus use NAME`. This command leaves the working tree, tracked files and Git ignore rules untouched.

Existing alias-only records still work with their original login files if the hint is absent or matches. Run `ghplus use NAME` once to pin the login. A changed hint cannot override that choice.

`doctor` checks Git’s effective author email against GitHub noreply addresses, the account profile email and, when necessary and available, verified account emails. It reports a warning or an unknown result without displaying addresses. Git author warnings do not fail authentication. `doctor --all` checks logins only.

Authentication storage stays with gh. The selected login supplies GH_TOKEN to the child process, replacing ambient credentials. Only run trusted gh extensions and aliases. Git author identity, SSH keys and Git transport credentials are separate. Run ghplus doctor before publishing to verify that the configured account is still authenticated. A valid login does not guarantee write access.

## Uninstall

Run `ghplus unbind` in each checkout where you want to clear the selection. Remove aliases with `ghplus profile remove NAME` if desired. Neither step logs you out of gh.

For the installation above, remove the optional shortcut only if it points to ghplus.

    [ "$(readlink ~/.local/bin/ghp)" != ghplus ] || rm ~/.local/bin/ghp
    rm ~/.local/bin/ghplus

## Contribute

Start with the [development guide](CONTRIBUTING.md) or [open an issue](https://github.com/justn-hyeok/ghplus/issues/new/choose). Use [private reporting](SECURITY.md) for security concerns.

[MIT license](LICENSE)
