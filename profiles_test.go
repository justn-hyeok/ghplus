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
	if got, _, err := resolveBinding(nil); err != nil || got != "" {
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
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, login string) {
		t.Helper()
		got, actual, err := resolveBinding(nil)
		if err != nil || got != name || actual != login {
			t.Fatal(got, actual, err)
		}
	}
	trust := filepath.Join(".git", "ghplus-profile")
	dir, err := profileDir()
	must(err)
	must(bind("home"))
	if _, err := os.Lstat(".ghplus"); !os.IsNotExist(err) {
		t.Fatal("created a shared hint", err)
	}
	before, err := os.Stat(trust)
	must(err)
	must(bind("home"))
	if after, err := os.Stat(trust); err != nil || !os.SameFile(before, after) {
		t.Fatal("rewrote unchanged binding", err)
	}
	check("home", "foo")
	must(unbind())
	check("", "")
	must(os.WriteFile(".ghplus", []byte("home\n"), 0600))
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("activated unconfirmed hint")
	}
	if name, err := localBindingName(); name != "" || err != nil {
		t.Fatal(name, err)
	}
	must(exec.Command("git", "add", "-f", ".ghplus").Run())
	must(os.WriteFile(filepath.Join(dir, "broken"), []byte("bad login"), 0600))
	must(bind("other"))
	check("other", "bar")
	must(unbind())
	must(exec.Command("git", "diff", "--exit-code", "--", ".ghplus").Run())
	must(os.WriteFile(filepath.Join(dir, "home"), []byte("foo\n"), 0600))
	must(os.WriteFile(trust, []byte("home\n"), 0600))
	check("home", "foo")
	must(os.WriteFile(".ghplus", []byte("other\n"), 0600))
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("accepted conflicting legacy hint")
	}
	must(os.Remove(".ghplus"))
	check("home", "foo")
	must(bind("home"))
	must(os.WriteFile(filepath.Join(dir, "home"), []byte("different\n"), 0600))
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("accepted a reassigned alias")
	}
	must(unbind())
	must(os.Symlink(".git/config", ".ghplus"))
	if _, _, err := resolveBinding(nil); err == nil {
		t.Fatal("followed a hint symlink")
	}
	must(os.Remove(".ghplus"))
	must(os.Symlink("config", trust))
	if bind("other") == nil || unbind() == nil {
		t.Fatal("accepted a binding symlink")
	}
	must(os.Remove(trust))
	must(os.WriteFile(".gitignore", []byte("/.ghplus\n"), 0600))
	must(os.WriteFile(".ghplus", []byte("home\n"), 0600))
	must(bind("other"))
	check("other", "bar")
	must(unbind())
	if data, err := os.ReadFile(".ghplus"); err != nil || string(data) != "home\n" {
		t.Fatal("changed ignored hint", err)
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

func TestGitExecutable(t *testing.T) {
	selected := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(selected, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVELOPER_DIR", "")
	t.Setenv("TOOLCHAINS", "")
	const launcher = "/usr/bin/git"
	for _, tc := range []struct{ name, goos, path, candidate, override, want string }{
		{"default Apple toolchain", "darwin", launcher, selected, "", selected},
		{"missing developer Git", "darwin", launcher, selected + "-missing", "", launcher},
		{"custom Git", "darwin", "/opt/bin/git", selected, "", "/opt/bin/git"},
		{"Linux", "linux", launcher, selected, "", launcher},
		{"developer directory", "darwin", launcher, selected, "DEVELOPER_DIR", launcher},
		{"toolchain override", "darwin", launcher, selected, "TOOLCHAINS", launcher},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.override != "" {
				t.Setenv(tc.override, "custom")
			}
			if got := gitExecutable(tc.goos, tc.path, tc.candidate); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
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

func TestConfigFailures(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(blocked, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{"relative", blocked} {
		t.Setenv("XDG_CONFIG_HOME", base)
		if err := checkAvailable("home"); err == nil {
			t.Fatal("invalid storage accepted")
		}
		if err := addProfile("home", "alice"); err == nil {
			t.Fatal("wrote to invalid storage")
		}
		if _, err := profileLogin("home"); err == nil {
			t.Fatal("read from invalid storage")
		}
		if err := run([]string{"profile", "list"}); err == nil {
			t.Fatal("reported an empty list for inaccessible storage")
		}
		if err := run([]string{"doctor", "--all"}); err == nil {
			t.Fatal("reported healthy profiles for inaccessible storage")
		}
	}
	if data, err := os.ReadFile(blocked); err != nil || string(data) != "keep" {
		t.Fatal("changed unrelated file")
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	if _, err := profileDir(); err == nil {
		t.Fatal("resolved a profile directory without a home")
	}
}

func TestDamagedProfiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := addProfile("good", "alice"); err != nil {
		t.Fatal(err)
	}
	dir, err := profileDir()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("v1\tbad login\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(".ghplus-pending")
	if list, err := profiles(); err != nil || list != "good\talice\n" {
		t.Fatal(list, err)
	}
	write("other")
	if list, err := profiles(); err == nil || list != "" {
		t.Fatal("partial list", list, err)
	}
	if got, err := profileLogin("good"); err != nil || got != "alice" {
		t.Fatal(got, err)
	}
}

func TestInvalidBindingRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ghplus-profile")
	for _, value := range []string{"", "../work", "work\t", "work\tbad login", "home\nwork", "home\t" + strings.Repeat("a", 170)} {
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := readBinding(path); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}
