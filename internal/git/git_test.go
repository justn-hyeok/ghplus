package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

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
	if got := Command("version").Path; got != path {
		t.Fatalf("ignored PATH: %s", got)
	}
	t.Setenv("PATH", "/usr/bin")
	for _, key := range []string{"DEVELOPER_DIR", "TOOLCHAINS"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "custom")
			if got := Command("version").Path; got != exec.Command("git").Path {
				t.Fatalf("ignored %s: %s", key, got)
			}
		})
	}
}
