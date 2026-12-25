package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

func TestAgentRoutes(t *testing.T) {
	for _, input := range []string{"whoami --json", "profile list --json", "doctor --json", "doctor --json --all", "context --local", "context --json", "pr 42 --json --compact", "ci 3 --json --failed-only", "ci 7 --summary", "schema pr", "agent install", "mcp"} {
		c, err := parseCommand(strings.Fields(input))
		if err != nil || c.action == forward && !c.json {
			t.Errorf("%s: %+v %v", input, c, err)
		}
	}
}

func TestAgentQueries(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("ROOT", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("BRANCH", "refs/heads/main")
	t.Setenv("ORIGIN", "git@github.com:org/demo.git")
	t.Setenv("MODE", "")
	fake := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+src), 0700); err != nil {
			t.Fatal(err)
		}
	}
	fake("git", `case "$1" in
 rev-parse)
 if test -n "$TRACE_GIT"; then echo rev >> "$TRACE_GIT"; fi
 case "$MODE" in
 outside) echo 'not a git repository' >&2; exit 128 ;;
 giterror) exit 128 ;;
 esac
 printf '%s\n' "$ROOT" "$ROOT"
 if test "$4" = "--symbolic-full-name"; then echo "$BRANCH"; fi ;;
 remote) echo "$ORIGIN" ;;
 branch) exit 1 ;;
 var) echo 'Test <alice@users.noreply.github.com> 1 +0000' ;;
 esac`)
	check := func(input, want string, fail bool) {
		t.Helper()
		args := strings.Fields(input)
		c, err := parseCommand(args)
		var value any
		if err == nil {
			value, err = query(c)
		}
		out, _ := json.Marshal(value)
		if err != nil {
			out = []byte(ErrorText(args, err))
		}
		if (err != nil) != fail || !json.Valid(out) || !strings.Contains(string(out), want) || strings.Contains(string(out), "private-data") {
			t.Fatalf("%s => %s (%v)", input, out, err)
		}
	}
	check("schema", "supportsJson", false)
	check("schema pr --json", "number", false)
	check("schema bogus", "INVALID_ARGUMENT", true)
	check("profile list --json", "[]", false)
	check("doctor --all --json", "no profiles", true)
	check("whoami --json", "PROFILE_NOT_BOUND", true)
	check("--profile missing whoami --json", "PROFILE_NOT_FOUND", true)
	check("doctor --bad --json", "INVALID_ARGUMENT", true)
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := profile.Bind("home"); err != nil {
		t.Fatal(err)
	}
	check("whoami --json", "alice", false)
	trace := filepath.Join(dir, "trace")
	t.Setenv("TRACE_GIT", trace)
	check("context --local", "org/demo", false)
	check("status --local --json", "org/demo", false)
	t.Setenv("TRACE_GIT", "")
	if data, err := os.ReadFile(trace); err != nil || string(data) != "rev\nrev\n" {
		t.Fatal(string(data), err)
	}
	check("context --local", `"authenticated":null`, false)
	if err := Run([]string{"mine"}); err != gh.ErrAuth {
		t.Fatalf("expected authentication error, got %v", err)
	}
	check("doctor --json", "AUTH_REQUIRED", true)
	check("mine --json", "AUTH_REQUIRED", true)
	check("context", "AUTH_REQUIRED", true)
	check("--profile missing context --local", "PROFILE_NOT_FOUND", true)
	t.Setenv("ORIGIN", "https://private-data@github.com/org/demo.git")
	check("context --local", `"repository":"org/demo"`, false)
	t.Setenv("ORIGIN", "file:///private-data")
	check("context", "needs a GitHub.com origin", true)
	t.Setenv("ORIGIN", "https://github.com/org/demo")
	t.Setenv("BRANCH", "HEAD")
	check("context", "checked-out branch", true)
	check("ci --json", "checked-out branch", true)
	t.Setenv("BRANCH", "refs/heads/main")
	t.Setenv("MODE", "outside")
	check("context", "NOT_IN_REPOSITORY", true)
	check("ci --json", "PROFILE_NOT_BOUND", true)
	t.Setenv("MODE", "giterror")
	check("context", "cannot locate", true)
	t.Setenv("MODE", "")
	fake("gh", `case "$1 $2" in
 "auth token") echo "$6";exit 0 ;;
 "api user") echo '{"login":"alice"}';exit 0 ;;
 esac
 case "$MODE:$1:$2" in
 pollfail:api:*/runs/42) echo "HTTP 429 private-data" >&2;exit 1 ;;
 pending:api:*/runs/42) echo '{"status":"queued"}';exit 0 ;;
 rerun:run:view) echo '{"databaseId":42,"status":"queued"}';exit 0 ;;
 brokenid:run:list) echo '[{"conclusion":"failure"}]';exit 0 ;;
 counts*:run:list) echo '[{"conclusion":"failure","databaseId":123}]';exit 0 ;;
 counts:run:view) echo 2;exit 0 ;;
 countserr:run:view) exit 1 ;;
 esac
 case "$MODE" in
 rate) echo "HTTP 429 private-data" >&2;exit 1 ;;
 auth) echo "HTTP 401 private-data" >&2;exit 1 ;;
 fail) echo private-data >&2;exit 1 ;;
 bad) echo broken;exit 0 ;;
 wrong) echo '{}';exit 0 ;;
 esac
 case "$1 $2" in
 "pr list") echo '[{"number":42}]' ;;
 "run list") echo '[]' ;;
 "pr view") echo '{"title":"demo"}' ;;
 "run view") if test "$4" = "--log-failed";then echo 'private-data Expected 42, got 1';else echo '{"databaseId":42,"status":"completed","conclusion":"failure"}';fi ;;
 "api "*/runs/42) echo '{"status":"completed"}' ;;
 "api "*/jobs*) echo '[{"name":"build","conclusion":"failure","steps":[{"name":"test","conclusion":"failure"},{"name":"checkout","conclusion":"success"}]},{"name":"private-data","conclusion":"success"}]' ;;
 *) echo '[]' ;;
 esac`)
	check("context --json", `"number":42`, false)
	check("status --local --json", `"gitAuthor":null`, false)
	check("status --json", `"gitAuthor":"matches`, false)
	check("schema doctor --fix", `"readOnly":false`, false)
	check("doctor --json", "matches", false)
	check("doctor --all --json", "authenticated", false)
	check("pr 42 --compact", "demo", false)
	check("ci --json", "[]", false)
	check("ci 42 --failed-only", "checkout", false)
	check("ci 42 --summary", "Expected 42, got 1", false)
	check("ci 42 --wait --summary", "Expected 42, got 1", false)
	check("--expect-login ALICE --profile home pr 42 --compact", "demo", false)
	check("--profile home --expect-login bob whoami --json", "LOGIN_MISMATCH", true)
	check("ready 42", "INVALID_RESPONSE", true)
	check("ci 42 --wait --timeout 60 --failed-only", `"conclusion":"failure"`, false)
	t.Setenv("MODE", "pollfail")
	check("ci 42 --wait", "RATE_LIMITED", true)
	t.Setenv("MODE", "pending")
	check("ci 42 --wait --timeout 1", `"code":"WAIT_TIMEOUT","message":"timed out before the workflow run completed","retryable":true`, true)
	t.Setenv("MODE", "rerun")
	check("ci 42 --wait", "INVALID_RESPONSE", true)
	t.Setenv("MODE", "counts")
	check("context", `"failedJobs":2`, false)
	for mode, code := range map[string]string{"brokenid": "INVALID_RESPONSE", "countserr": "GITHUB_ERROR", "bad": "INVALID_RESPONSE", "wrong": "INVALID_RESPONSE", "fail": "GITHUB_ERROR", "rate": "RATE_LIMITED", "auth": "AUTH_REQUIRED"} {
		t.Setenv("MODE", mode)
		check("context", code, true)
	}
	t.Setenv("MODE", "fail")
	check("ci 42 --json", "GITHUB_ERROR", true)
	check("pr 42 --review", "GITHUB_ERROR", true)
	if err := profile.Add("other", "bob"); err != nil {
		t.Fatal(err)
	}
	check("--profile other --expect-login bob pr 42 --review", "LOGIN_MISMATCH", true)
	check("--profile other doctor --json", "LOGIN_MISMATCH", true)
	check("doctor --all --json", "PROFILE_CHECK_FAILED", true)
	t.Setenv("XDG_CONFIG_HOME", "relative")
	check("profile list --json", "absolute", true)
}

func TestAgentCLI(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, input := range []string{"agent install", "agent install claude", "schema ci", "profile list --json"} {
		if err := Run(strings.Fields(input)); err != nil {
			t.Fatal(err)
		}
	}
	for _, input := range []string{"agent install bad", "mcp --bad", "context --bad", "ci 3 --summary --failed-only", "ci 7 --bad", "--profile one agent install"} {
		if _, err := parseCommand(strings.Fields(input)); err == nil {
			t.Fatal(input)
		}
	}
	pipe, err := os.CreateTemp(t.TempDir(), "requests")
	if err != nil {
		t.Fatal(err)
	}
	defer pipe.Close()
	_, err = pipe.WriteString(`{"jsonrpc":"2.0","method":"initialize","params":{},"id":1}
{"jsonrpc":"2.0","method":"tools/call","id":2,"params":{"name":"ghplus_profile_list"}}
{"jsonrpc":"2.0","method":"tools/call","id":3,"params":{"name":"ghplus_ci","arguments":{"runId":4,"summary":true,"failed-only":true}}}
`)
	if err != nil {
		t.Fatal(err)
	}
	pipe.Seek(0, 0)
	old := os.Stdin
	os.Stdin = pipe
	defer func() { os.Stdin = old }()
	if err := Run([]string{"mcp"}); err != nil {
		t.Fatal(err)
	}
}

func TestOutputModes(t *testing.T) {
	c, err := parseCommand(strings.Fields("pr 42 --json --compact"))
	if err != nil || !c.json || len(c.args) != 5 || strings.Contains(c.args[4], "statusCheckRollup") || !strings.Contains(c.args[4], "mergeable") {
		t.Fatal(c, err)
	}
	for _, input := range []string{"-- pr 42 --json", "pr list --json number", "api user --json"} {
		c, err := parseCommand(strings.Fields(input))
		if err != nil || c.json {
			t.Fatal(input, c, err)
		}
	}
}
