package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	if got, err := bound(nil); err != nil || got != "" {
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
	if err = os.WriteFile(".ghplus", []byte("home\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = bind("home"); err != nil {
		t.Fatal(err)
	}
	if err = exec.Command("git", "check-ignore", "-q", ".ghplus").Run(); err != nil {
		t.Error("existing .ghplus not ignored", err)
	}
	trust := filepath.Join(".git", "ghplus-profile")
	before, err := os.Stat(trust)
	if err != nil {
		t.Fatal(err)
	}
	if err = bind("home"); err != nil {
		t.Fatal(err)
	}
	if after, err := os.Stat(trust); err != nil || !os.SameFile(before, after) {
		t.Fatal("rewrote unchanged binding", err)
	}
	dir, err := profileDir()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "broken"), []byte("bad login"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = bind("other"); err != nil {
		t.Fatal(err)
	}
	if got, err := bound(nil); err != nil || got != "other" {
		t.Fatal(got, err)
	}
	if err = os.WriteFile(".ghplus", []byte("home\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := bound(nil); err == nil {
		t.Fatal("unconfirmed binding accepted")
	}
	if err = os.Remove(".ghplus"); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(".git/config", ".ghplus"); err != nil {
		t.Fatal(err)
	}
	if err = bind("home"); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestProfileLogin(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := addProfile("Home", "alice"); err != nil {
		t.Fatal(err)
	}
	dir, err := profileDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := addProfile("Alice", "bob"); err != nil {
		t.Fatal(err)
	}
	if got, err := profiles(); err != nil || got != "Alice\tbob\nHome\talice\n" {
		t.Fatal(got, err)
	}
	if err = os.Symlink("Home", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if got, err := profileLogin("Home"); err != nil || got != "alice" {
		t.Fatal(got, err)
	}
	for _, name := range []string{"", "home", "../Home", "link"} {
		if _, err := profileLogin(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if got, err := profiles(); err == nil || got != "" {
		t.Error("list accepted symlink")
	}
}

func TestGitCommandHonorsOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if got := gitCommand("version").Path; got != path {
		t.Fatalf("ignored PATH: %s", got)
	}
	t.Setenv("PATH", "/usr/bin")
	for _, key := range []string{"DEVELOPER_DIR", "TOOLCHAINS"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "custom")
			if got := gitCommand("version").Path; got != exec.Command("git").Path {
				t.Fatalf("ignored %s: %s", key, got)
			}
		})
	}
}

func TestProfileAndLoginNames(t *testing.T) {
	for _, tc := range []struct {
		name           string
		profile, login bool
	}{
		{"", false, false}, {"A", true, true}, {"0aZ-_", true, true}, {"a.b", true, false},
		{".a", false, false}, {"-a", false, false}, {"_a", false, false}, {"a/b", false, false},
		{"a한", false, false}, {"a\n", false, false},
		{strings.Repeat("a", 64), true, true}, {strings.Repeat("a", 65), false, true},
		{strings.Repeat("a", 100), false, true}, {strings.Repeat("a", 101), false, false},
	} {
		if validProfileName(tc.name) != tc.profile || validLogin(tc.name) != tc.login {
			t.Errorf("unexpected validation for %q", tc.name)
		}
	}
}
