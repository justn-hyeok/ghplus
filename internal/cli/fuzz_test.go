package cli

import (
	"slices"
	"strings"
	"testing"

	"ghplus/internal/gh"
)

func FuzzCommand(f *testing.F) {
	for _, input := range []string{"", "use work", "profile remove old", "doctor --all", "unbind", "init home", "auth login", "-- auth login", "ci 18446744073709551615 --json", "pr 1 --help", "-- ci 1", "api user -f --help", "--profile other whoami"} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		args := strings.Split(input, " ")
		if input == "" {
			args = nil
		}
		c, err := parseCommand(append([]string{"--profile", "home"}, args...))
		if err != nil {
			return
		}
		if c.name != "home" {
			t.Fatalf("lost profile: %+v", c)
		}
		switch c.action {
		case manage, attach, detach, diagnoseAll, repair, importLogins:
			t.Fatalf("unexpected global action: %+v", c)
		case forward:
			if len(c.args) > 0 && c.args[0] == "auth" {
				t.Fatal("forwarded auth")
			}
			if len(args) > 0 && args[0] == "--" && !slices.Equal(c.args, args[1:]) {
				t.Fatal("changed literal arguments")
			}
		case runJobs:
			if len(c.args) != 3 || c.args[0] != "ci" || !gh.ValidID(c.args[1]) || c.args[2] != "--json" {
				t.Fatalf("invalid run: %+v", c)
			}
		}
	})
}
