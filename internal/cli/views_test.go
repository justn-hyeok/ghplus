package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ghplus/internal/ci"
	"ghplus/internal/profile"
)

func TestView(t *testing.T) {
	for _, tc := range []struct{ input, prefix string }{
		{"", "pr status"}, {"--json", "pr status --json"}, {"pr 42", "pr view 42 --json"},
		{"ci 7", "run view 7 --log-failed"},
		{"mine", "search prs --author=@me --state=open"}, {"inbox", "api notifications --jq"},
	} {
		c, err := parseCommand(strings.Fields(tc.input))
		got := c.args
		if err != nil || !strings.HasPrefix(strings.Join(got, " "), tc.prefix) {
			t.Errorf("%q: %v, %v", tc.input, got, err)
		}
	}
	for _, input := range []string{"pr list", "pr view 42 --json number", "api user", "issue list --json", "pr 7 --web", "inbox --json"} {
		want := strings.Fields(input)
		if input == "inbox --json" {
			want = []string{"api", "notifications"}
		}
		c, err := parseCommand(strings.Fields(input))
		got := c.args
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %v, %v", input, got, err)
		}
	}
	if _, err := parseCommand([]string{"ci", "oops"}); err == nil {
		t.Error("invalid run ID accepted")
	}
}

func TestCIBoundBranch(t *testing.T) {
	dir := t.TempDir()
	fake := `#!/bin/sh
test "$1" = rev-parse || exit 2
printf '%s\n' "$ROOT" "$ROOT" refs/heads/fix/ci`
	for file, data := range map[string]string{"git": fake, ".ghplus": "home", "ghplus-profile": "home\talice"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("ROOT", dir)

	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	c := command{action: branchRuns}
	login, branch, err := c.resolve()
	if err != nil || c.name != "home" || login != "alice" {
		t.Fatal(c.name, login, err)
	}
	got, err := ci.BranchArgs(branch, false)
	if err != nil || !slices.Equal(got, []string{"run", "list", "--branch", "fix/ci"}) {
		t.Fatal(got, err)
	}
}
