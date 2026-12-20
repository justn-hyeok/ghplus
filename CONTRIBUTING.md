# Contributing to ghplus

Bug reports, documentation fixes, tests and code changes are welcome. For a new command, open a feature request first so we can check for conflicts with existing gh syntax.

## Run locally

Fork the repository and clone your fork. Use macOS or Linux with Git and Go 1.23 or newer. Unit tests use temporary checkouts and simulated GitHub responses. You can run them without a GitHub account.

    git switch -c fix/short-description
    go build -o ghplus .
    ./ghplus --help
    gofmt -l .
    go vet ./...
    go test -race -shuffle=on -coverpkg=./... -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

Use the total from `go tool cover` for the combined result. CI checks that every statement runs in at least one test binary. Run as an ordinary user so file permission tests run. For parser changes, try a short fuzz run too.

    go test -run '^$' -fuzz '^FuzzCommand$' -fuzztime=10s ./internal/cli
    go test -run '^$' -fuzz '^FuzzNames$' -fuzztime=10s ./internal/profile

## Find the right code

- `main.go` runs the CLI and reports errors. Its subprocess tests live in `main_test.go`.
- [internal/agent](internal/agent) owns the skill, schema and read-only MCP transport. Keep MCP calls limited to validated queries.
- [internal/cli](internal/cli) parses commands, expands shortcuts and coordinates account checks. Keep literal forwarding with `--` working.
- [internal/profile](internal/profile) stores aliases and worktree bindings. A cloned repository must never select a login on its own.
- [internal/git](internal/git) selects Git and discovers the checkout and branch.
- [internal/gh](internal/gh) isolates gh processes and assembles CI run details. Keep credentials scoped to one invocation.

Keep tests next to the code they exercise.

## Submit a change

Keep each pull request focused. For a bug, include a regression test with a temporary config directory and a fake gh executable when needed. Use fictional accounts and remove local paths, credentials and private repository details from examples.

Format changed Go files with gofmt. Push the branch to your fork and open a pull request against main. Include the user-visible change, the checks you ran and any impact on existing profiles. Be respectful and review the change, not the person.

Contributions are accepted under the [MIT license](LICENSE). Report security issues [privately](SECURITY.md).

## Rehearse a release

Run `bash .github/scripts/package.sh "" "$(mktemp -d)/dist"` with Go, Git, jq, tar and shasum. The script prints the build revision and verifies checksums for macOS and Linux on arm64 and amd64. Pull requests and manual CI runs also build the archives and run the Linux binary. Neither can publish.

For maintainers, update `Version` in `internal/agent/schema.go` and the download examples in both [English](docs/guide.md) and [Korean](docs/guide.ko.md) together. Merge to main and check CI before pushing a stable `vX.Y.Z` tag on that commit. **Pushing the tag publishes a release.** Both test jobs and packaging must pass. CI checks the schema version, main history, remote tag target and latest release before creating release notes and attaching the four archives and `SHA256SUMS`. Inspect any existing draft before retrying a failed upload.

The [Homebrew tap](https://github.com/justn-hyeok/homebrew-tap#updating-the-formula) checks for releases twice an hour. Its maintainers can also run the sync manually.
