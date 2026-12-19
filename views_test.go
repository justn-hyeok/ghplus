package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestView(t *testing.T) {
	for _, tc := range []struct{ input, prefix string }{
		{"", "pr status"}, {"--json", "pr status --json"}, {"pr 42", "pr view 42 --json"},
		{"ci 7", "run view 7 --log-failed"},
		{"mine", "search prs --author=@me --state=open"}, {"inbox", "api notifications --jq"},
	} {
		got, err := view(strings.Fields(tc.input), "")
		if err != nil || !strings.HasPrefix(strings.Join(got, " "), tc.prefix) {
			t.Errorf("%q: %v, %v", tc.input, got, err)
		}
	}
	for _, input := range []string{"pr list", "pr view 42 --json number", "api user", "issue list --json", "pr 7 --web", "inbox --json"} {
		want := strings.Fields(input)
		if input == "inbox --json" {
			want = []string{"api", "notifications"}
		}
		got, err := view(strings.Fields(input), "")
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %v, %v", input, got, err)
		}
	}
	if _, err := view([]string{"ci", "oops"}, ""); err == nil {
		t.Error("invalid run ID accepted")
	}
}

func TestCIBranch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\necho 'fix/a+b&c'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := view([]string{"ci", "--json"}, "")
	if err != nil || len(got) != 4 || got[0] != "api" || got[1] != "repos/{owner}/{repo}/actions/runs?per_page=20&exclude_pull_requests=true&branch=fix%2Fa%2Bb%26c" || got[2] != "--jq" {
		t.Fatal(got, err)
	}
	got, err = view([]string{"ci"}, "")
	if err != nil || !slices.Equal(got, []string{"run", "list", "--branch", "fix/a+b&c"}) {
		t.Fatal(got, err)
	}
}

func TestDetailID(t *testing.T) {
	for input, want := range map[string]string{"ci 7 --json": "7", "ci 7": "", "ci --json": "", "-- ci 7 --json": "", "ci 0 --json": "", "ci 42/steps --json": "", "ci 18446744073709551616 --json": ""} {
		if got := detailID(strings.Fields(input)); got != want {
			t.Errorf("%s: got %q", input, got)
		}
	}
}

func TestCIBoundBranch(t *testing.T) {
	dir := t.TempDir()
	fake := `#!/bin/sh
test "$1" = rev-parse || exit 2
printf '%s\n' "$ROOT" "$ROOT" info/exclude refs/heads/fix/ci`
	for file, data := range map[string]string{"git": fake, ".ghplus": "home", "ghplus-profile": "home"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("ROOT", dir)
	var branch string
	if name, err := bound(&branch); err != nil || name != "home" {
		t.Fatal(name, err)
	}
	got, err := view([]string{"ci"}, branch)
	if err != nil || !slices.Equal(got, []string{"run", "list", "--branch", "fix/ci"}) {
		t.Fatal(got, err)
	}
}
