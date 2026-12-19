package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestExecFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := addProfile("home", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\necho dummy\n"), 0700); err != nil {
		t.Fatal(err)
	}
	// A NUL makes exec fail without replacing the test process.
	if err := run([]string{"--profile", "home", "api", "bad\x00arg"}); !errors.Is(err, syscall.EINVAL) {
		t.Fatal(err)
	}
}

func TestConcurrentRegistration(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := addProfile("existing", "eve"); err != nil {
		t.Fatal(err)
	}
	fake := `#!/bin/sh
echo bob > "$XDG_CONFIG_HOME/ghplus/profiles/home"
echo '{"login":"alice"}'`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	if err := profile([]string{"add", "home"}); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if got, err := profileLogin("home"); err != nil || got != "bob" {
		t.Fatal(got, err)
	}
}

func TestInvalidStorage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "ghplus", "profiles")
	if err := saveAlias(filepath.Join(path, "home"), "alice", false); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := profileLogin("home"); !errors.Is(err, syscall.ENOTDIR) {
		t.Fatal(err)
	}
	if _, _, err := readBinding(filepath.Join(path, "binding")); !errors.Is(err, syscall.ENOTDIR) {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	if err := changeProfile("home", ""); err == nil {
		t.Fatal("accepted relative config directory")
	}
}

func TestStoragePermissions(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses file permissions")
	}
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("PATH", base)
	if err := addProfile("home", "alice"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(base, "ghplus", "profiles")
	path := filepath.Join(dir, "home")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readBinding(path); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	if _, err := profileLogin("home"); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0700)
	if _, err := profileLogin("home"); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "git"), []byte("#!/bin/sh\necho not a git repository >&2\nexit 128\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := changeProfile("home", ""); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	if got, err := profileLogin("home"); err != nil || got != "alice" {
		t.Fatal(got, err)
	}
}

type closeFailure struct{ *os.File }

func (f closeFailure) Close() error {
	return errors.Join(f.File.Close(), syscall.EIO)
}

func TestFailedAliasReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "home")
	if err := os.WriteFile(path, []byte("alice\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(dir, "pending")
	if err != nil {
		t.Fatal(err)
	}
	if err := publishAlias(closeFailure{f}, path, "bob", true); !errors.Is(err, syscall.EIO) {
		t.Fatal(err)
	}
	readOnly, err := os.Open(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if err := publishAlias(readOnly, path, "eve", true); !errors.Is(err, syscall.EBADF) {
		t.Fatal(err)
	}
	if err := readOnly.Close(); !errors.Is(err, os.ErrClosed) {
		t.Fatal("write failure left file open", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "alice\n" {
		t.Fatal(string(data), err)
	}
}
