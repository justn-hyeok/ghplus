package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestProfileBinding(t *testing.T) {
	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	if err = os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	if got, err := bound(); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if err = exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err = addProfile("../escape", "foo"); err == nil {
		t.Fatal("invalid profile accepted")
	}
	if err = addProfile("home", "foo"); err != nil {
		t.Fatal(err)
	}
	if err = addProfile("home", "bar"); err == nil {
		t.Fatal("remapped profile")
	}
	if err = addProfile("other", "bar"); err != nil {
		t.Fatal(err)
	}
	if err = bind("home"); err != nil {
		t.Fatal(err)
	}
	if err = exec.Command("git", "check-ignore", "-q", ".plusgh").Run(); err != nil {
		t.Fatal(err)
	}
	if err = bind("other"); err != nil {
		t.Fatal(err)
	}
	if got, err := bound(); err != nil || got != "other" {
		t.Fatal(got, err)
	}
	if err = os.WriteFile(".plusgh", []byte("home\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := bound(); err == nil {
		t.Fatal("unconfirmed binding accepted")
	}
	if err = os.Remove(".plusgh"); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(".git/config", ".plusgh"); err != nil {
		t.Fatal(err)
	}
	if err = bind("home"); err == nil {
		t.Fatal("symlink accepted")
	}
}
