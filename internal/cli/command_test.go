package cli

import (
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	for input, want := range map[string]action{
		"status": forward, "-- status --json": forward, "switch a --json": attach, "doctor --fix": repair, "version": offline, "completion -s zsh": offline, "-- version": offline, "--": forward,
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
	for _, input := range []string{"switch --json", "switch ../bad", "switch a --json --json", "--profile a switch b", "doctor --all --fix", "--profile a doctor --fix", "doctor --fix --dry-run --dry-run", "--profile", "--profile a doctor --all", "--profile a use b", "auth login", "-- auth login", "ci 0 --json", "ci 42/steps --json", "ci 18446744073709551616 --json"} {
		if _, err := parseCommand(strings.Fields(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
