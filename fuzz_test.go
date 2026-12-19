package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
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
		case manage, attach, detach, diagnoseAll:
			t.Fatalf("unexpected global action: %+v", c)
		case forward:
			if len(c.args) > 0 && c.args[0] == "auth" {
				t.Fatal("forwarded auth")
			}
			if len(args) > 0 && args[0] == "--" && !slices.Equal(c.args, args[1:]) {
				t.Fatal("changed literal arguments")
			}
		case runJobs:
			if len(c.args) != 3 || c.args[0] != "ci" || !validID(c.args[1]) || c.args[2] != "--json" {
				t.Fatalf("invalid run: %+v", c)
			}
		}
	})
}

func FuzzNames(f *testing.F) {
	profile := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	login := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,99}$`)
	for _, s := range []string{"", "../home", "work.local", "a\tb", "a\n", "한글", "a\x00b", "a_b-c", strings.Repeat("a", 64), strings.Repeat("a", 65), strings.Repeat("b", 100), strings.Repeat("b", 101)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if validProfileName(s) != profile.MatchString(s) || validLogin(s) != login.MatchString(s) {
			t.Fatalf("unexpected name validation: %q", s)
		}
	})
}
