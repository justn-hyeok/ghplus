package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
