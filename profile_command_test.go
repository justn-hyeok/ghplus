package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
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
	must(addProfile("home", "alice"))
	must(addProfile("work", "bob"))
	for _, r := range repos {
		cd(r)
		must(exec.Command("git", "init", "-q").Run())
		must(bind("home"))
	}
	for _, newName := range []string{"work", "", "../other"} {
		if profile([]string{"rename", "home", newName}) == nil {
			t.Fatal("accepted invalid rename", newName)
		}
	}
	must(profile([]string{"rename", "home", "private"}))
	name, login, err := resolveBinding(nil)
	if err != nil || name != "private" || login != "alice" {
		t.Fatal(name, login, err)
	}
	if _, err := profileLogin("home"); err == nil {
		t.Fatal("old name still present")
	}
	must(addProfile("home", "bob"))
	cd(repos[0])
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("accepted a different login under a reused name")
	}
	must(os.WriteFile(filepath.Join(".git", "ghplus-profile"), []byte("home\n"), 0600))
	must(os.WriteFile(".ghplus", []byte("home\n"), 0600))
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("reused alias accepted by legacy trust")
	}
	cd(repos[1])
	must(profile([]string{"remove", "private"}))
	if _, err := profileLogin("private"); err == nil {
		t.Fatal("profile not removed")
	}
	if got, err := localBindingName(); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if got, err := profileLogin("work"); err != nil || got != "bob" {
		t.Fatal(got, err)
	}
}
