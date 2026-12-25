package cli

import (
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	for input, want := range map[string]action{
		"ready 7": readyPR, "pr 7 --review": reviewPR, "ci 7 --wait": runJobs, "ci 7 --timeout 600 --wait": runJobs, "status": forward, "-- status --json": forward, "switch a --json": attach, "doctor --fix": repair, "version": offline, "completion -s zsh": offline, "-- version": offline, "--": forward,
		"--help": showHelp, "pr 42 --help": showHelp, "help ci": showHelp, "pr list --help": offline,
		"profile rename a b": manage, "profile remove a": manage, "unbind": detach, "init a": attach, "use b": attach,
		"doctor --all": diagnoseAll, "--profile a doctor": diagnose,
		"ci 7 --json": runJobs, "ci 7": forward, "ci --json": branchRuns, "ci": branchRuns, "-- ci 7 --json": forward,
	} {
		c, err := parseCommand(strings.Fields(input))
		if err != nil || c.action != want {
			t.Errorf("%s: %+v %v", input, c, err)
		}
	}
	for _, input := range []string{
		"--expect-login", "--expect-login ../bad", "--expect-login a --expect-login b whoami",
		"--expect-login a profile list", "--expect-login a switch b", "--profile a --profile b mine",
		"ready", "ready 0", "ready 4 --merge", "pr 7 --compact --review",
		"pr 7 --review --bad", "pr 7 --bad --review", "ci --wait",
		"ci 7 --wait --timeout", "ci 7 --wait --timeout 0", "ci 7 --timeout --wait", "ci 7 --wait --timeout 2147483648", "ci 7 --timeout 600", "ci --timeout 600", "pr 7 --review --timeout 600",
		"switch --json", "switch ../bad", "switch a --json --json", "--profile a switch b",
		"doctor --all --fix", "--profile a doctor --fix", "doctor --fix --dry-run --dry-run",
		"--profile", "--profile a doctor --all",
		"--profile a use b", "auth login", "-- auth login",
		"ci 0 --json", "ci 42/steps --json", "ci 18446744073709551616 --json",
	} {
		if _, err := parseCommand(strings.Fields(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
