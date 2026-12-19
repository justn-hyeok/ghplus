# plusgh

Run GitHub CLI with a different GitHub.com login per checkout. Each command runs with its own account, so two terminals can use different profiles at the same time.

## Start

Requires macOS or Linux, Git, Go 1.23+ and a recent gh with support for gh auth token --user. Install from the source directory with:

    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/plusgh .

Put ~/.local/bin on PATH. Sign in with gh first. Register the current login or name a login already saved by gh.

    plusgh profile add personal
    plusgh profile add work your-work-login
    plusgh profile list

Inside a Git checkout:

    plusgh init personal
    plusgh whoami
    plusgh use work
    plusgh --profile personal mine

The override lasts for one command. Use it outside a checkout too. Version, help, gh config list and gh config get work without a binding or login. Other GitHub operations require a binding or an explicit profile.

## Shortcuts

| Command | Result |
| --- | --- |
| plusgh | PR status for this repository |
| plusgh pr 42 | Change size, reviews, checks and merge state |
| plusgh ci | Recent workflow runs on this branch |
| plusgh ci 123456 | Failed step logs. With --json, run and job details |
| plusgh mine | Open PRs authored by the selected account |
| plusgh inbox | First page of unread notifications |
| plusgh whoami | Show the locally configured profile and login, even offline |
| plusgh doctor | Verify account and API access, show gh path |

Append --json to a dashboard or query shortcut. Other commands pass through, e.g. plusgh pr list. Use plusgh -- pr status to bypass shortcuts. Run gh auth directly to manage sign-ins.

## Scope

Aliases live under $XDG_CONFIG_HOME/plusgh/profiles (default ~/.config/plusgh/profiles). Each file contains only a login. The .plusgh file contains one alias. A matching confirmation in the worktree Git directory is required. Each init or use ensures /.plusgh is listed in Git’s local info/exclude. Already tracked files remain tracked. Run plusgh use NAME to confirm an existing matching file.

Authentication storage stays with gh. The selected login supplies GH_TOKEN to the child process, replacing ambient credentials. Only run trusted gh extensions and aliases. Git author identity, SSH keys and Git transport credentials are separate. Run plusgh doctor before publishing to verify that the configured account is still authenticated. A valid login does not guarantee write access.

Run go test ./... and go vet ./... to verify changes.
