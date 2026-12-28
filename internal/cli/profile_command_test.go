package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

func TestProfileLifecycle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	repos := []string{t.TempDir(), t.TempDir()}
	cd := func(p string) {
		t.Helper()
		if err := os.Chdir(p); err != nil {
			t.Fatal(err)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(profile.Add("home", "alice"))
	must(profile.Add("work", "bob"))
	for _, r := range repos {
		cd(r)
		must(exec.Command("git", "init", "-q").Run())
		must(profile.Bind("home"))
	}
	for _, newName := range []string{"work", "", "../other"} {
		if profileCommand([]string{"rename", "home", newName}) == nil {
			t.Fatal("accepted invalid rename", newName)
		}
	}
	must(profileCommand([]string{"rename", "home", "private"}))
	name, login, err := profile.ResolveBinding(nil)
	if err != nil || name != "private" || login != "alice" {
		t.Fatal(name, login, err)
	}
	if _, err := profile.Login("home"); err == nil {
		t.Fatal("old name still present")
	}
	cd(repos[0])
	args := []string{"whoami"}
	if err := Run(args); err == nil || !strings.Contains(ErrorText(args, err), "ghplus doctor --fix --dry-run --json") {
		t.Fatal("missing rename preview", err)
	}
	must(Run(strings.Fields("doctor --fix --dry-run --json")))
	must(profile.Add("home", "bob"))
	if _, _, err := profile.ResolveBinding(nil); err == nil {
		t.Fatal("accepted a different login under a reused name")
	}
	if err := profileCommand([]string{"rename", "home", "moved"}); err == nil {
		t.Fatal("renamed a profile with a mismatched login")
	}
	if got, err := profile.Login("home"); err != nil || got != "bob" {
		t.Fatal("changed original profile", got, err)
	}
	if _, err := profile.Login("moved"); err == nil {
		t.Fatal("created alias on failed rename")
	}
	must(os.WriteFile(filepath.Join(".git", "ghplus-profile"), []byte("home\n"), 0600))
	must(os.WriteFile(".ghplus", []byte("home\n"), 0600))
	if _, _, err := profile.ResolveBinding(nil); err == nil {
		t.Fatal("reused alias accepted by legacy trust")
	}
	cd(repos[1])
	must(profileCommand([]string{"remove", "private"}))
	if _, err := profile.Login("private"); err == nil {
		t.Fatal("profile not removed")
	}
	if got, _, err := profile.ResolveBinding(nil); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if got, err := profile.Login("work"); err != nil || got != "bob" {
		t.Fatal(got, err)
	}
}

func TestRenameRollback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := profile.Add("old", "alice"); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(dir, "ghplus-profile")
	if err := os.WriteFile(record, []byte("old\talice\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Simulate losing access to the worktree after creating the new alias.
	git := `#!/bin/sh
root=$XDG_CONFIG_HOME
if test -e "$root/ghplus/profiles/new"; then exit 128; fi
printf '%s\n' "$root" "$root"`
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(git), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"profile", "rename", "old", "new"}); err == nil {
		t.Fatal("accepted failed rebind")
	}
	if list, err := profile.List(); err != nil || list != "old\talice\n" {
		t.Fatal(list, err)
	}
	if name, login, err := profile.ResolveBinding(nil); err != nil || name != "old" || login != "alice" {
		t.Fatal(name, login, err)
	}
}
