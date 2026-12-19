# Contributing to ghplus

Bug reports, documentation fixes, tests and code changes are welcome. For a new command, open a feature request first so we can check for conflicts with existing gh syntax.

## Run locally

Fork the repository and clone your fork. Use macOS or Linux with Git and Go 1.23 or newer. Unit tests use temporary checkouts and simulated GitHub responses. You can run them without a GitHub account.

    git switch -c fix/short-description
    go build -o ghplus .
    ./ghplus --help
    gofmt -l .
    go vet ./...
    go test -race -shuffle=on -cover ./...

Run as an ordinary user so file permission tests run. For parser changes, try a short fuzz run too.

    go test -run '^$' -fuzz '^FuzzCommand$' -fuzztime=10s
    go test -run '^$' -fuzz '^FuzzNames$' -fuzztime=10s

## Find the right code

- For command routing, start in `command.go` and add cases in `command_test.go`. Keep literal forwarding with `--` working.
- For shortcuts, see `views.go` and `detail.go`. Check both human and JSON output.
- For account selection, see `profiles.go`, `binding.go` and `gh.go`. Keep credentials scoped to one invocation. A cloned repository must never select a login on its own.

## Submit a change

Keep each pull request focused. For a bug, include a regression test with a temporary config directory and a fake gh executable when needed. Use fictional accounts and remove local paths, credentials and private repository details from examples.

Format changed Go files with gofmt. Push the branch to your fork and open a pull request against main. Include the user-visible change, the checks you ran and any impact on existing profiles. Be respectful and review the change, not the person.

Contributions are accepted under the [MIT license](LICENSE). Report security issues [privately](SECURITY.md).
