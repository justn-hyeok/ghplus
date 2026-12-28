package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/agent"
	"ghplus/internal/cli"
	"ghplus/internal/profile"
)

func TestLocalCommands(t *testing.T) {
	if os.Getenv("GHPLUS_LOCAL_CHILD") == "1" {
		for i, arg := range os.Args {
			if arg == "--" {
				os.Args = os.Args[i:]
				main()
				os.Exit(0)
			}
		}
		t.Fatal("missing command")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	t.Setenv("GHPLUS_LOCAL_CHILD", "1")
	if err := profile.Add("one", "alice"); err != nil {
		t.Fatal(err)
	}
	fake := `#!/bin/sh
case "$1" in
  help|version|--version|config|alias|completion) echo "$@" ;;
  auth) echo token ;;
  api) echo '{"status":"in_progress"}' ;;
  *) exit 3 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for input, want := range map[string]string{
		"--ghplus-version":            "ghplus " + agent.Version,
		"-- --version":                "--version",
		"-- version":                  "version",
		"-- alias list":               "alias list",
		"alias list":                  "alias list",
		"alias set custom status":     "",
		"completion -s zsh":           "completion -s zsh",
		"-- run list":                 "",
		"config list":                 "config list",
		"config get editor":           "config get editor",
		"config set editor vim":       "",
		"whoami --help":               strings.TrimSpace(cli.Help),
		"--profile one whoami":        "one → github.com/alice",
		"--version":                   "--version",
		"version":                     "version",
		"help pr":                     "help pr",
		"pr list --help":              "help pr list",
		"--profile one doctor":        "",
		"issue create --title --help": "",
		"run list":                    "",
	} {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestLocalCommands$", "--"}, strings.Fields(input)...)...)
		out, err := cmd.Output()
		if (err != nil) != (want == "") || strings.TrimSpace(string(out)) != want {
			t.Errorf("%s: %q, %v", input, out, err)
		}
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLocalCommands$", "--", "--profile", "one", "ci", "7", "--wait", "--timeout", "1")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, _ := cmd.Output()
	if cmd.ProcessState.ExitCode() != 124 || len(out) != 0 || !strings.Contains(stderr.String(), "WAIT_TIMEOUT") {
		t.Errorf("timeout: exit %d, stdout %q, stderr %q", cmd.ProcessState.ExitCode(), out, stderr.String())
	}
}

func TestOfflineGuidance(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GHPLUS_LOCAL_CHILD", "1")
	t.Setenv("PATH", dir)
	empty := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", empty)
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n: > \"$XDG_CONFIG_HOME/called\"\nexit 3\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\necho \"$PWD\"\necho \"$PWD\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"whoami", "init work", "profile list", "profile list --json", "whoami --json", "ci --help", "help ci", "ci -h", "--ghplus-version"} {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestLocalCommands$", "--"}, strings.Fields(input)...)...)
		cmd.Dir = empty
		var diagnostic strings.Builder
		cmd.Stderr = &diagnostic
		data, err := cmd.Output()
		stdout, stderr := string(data), diagnostic.String()
		switch input {
		case "--ghplus-version":
			if err != nil || stdout != "ghplus "+agent.Version+"\n" || stderr != "" {
				t.Fatal(input, stdout, stderr, err)
			}
		case "profile list --json":
			if err != nil || stdout != "[]\n" || stderr != "" {
				t.Fatal(input, stdout, stderr, err)
			}
		case "whoami --json":
			if err == nil || stdout != "" || !strings.Contains(stderr, "PROFILE_NOT_BOUND") || strings.Contains(stderr, "profile add") {
				t.Fatal(input, stdout, stderr, err)
			}
		case "ci --help", "help ci", "ci -h":
			for _, flag := range []string{"--head", "--timeout SECONDS", "--wait", "--json", "--failed-only | --summary"} {
				if err != nil || stderr != "" || !strings.Contains(stdout, flag) {
					t.Fatal(input, flag, stdout, stderr, err)
				}
			}
		default:
			if (err == nil) != (input == "profile list") || stdout != "" || !strings.Contains(stderr, "ghplus profile add NAME LOGIN, then ghplus init NAME") {
				t.Fatal(input, stdout, stderr, err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(empty, "called")); !os.IsNotExist(err) {
		t.Fatal("offline command invoked gh")
	}
}
