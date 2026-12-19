package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestConcurrentProfiles(t *testing.T) {
	if os.Getenv("PLUSGH_TEST_CHILD") == "1" {
		if err := run([]string{"--profile", os.Getenv("TEST_ALIAS"), "api", "user"}); err != nil {
			t.Fatal(err)
		}
		t.Fatal("expected exec")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("GH_TOKEN", "ambient")
	t.Setenv("GITHUB_TOKEN", "ambient")
	fake := `#!/bin/sh
test -z "$GITHUB_TOKEN" || exit 2
case "$1 $2" in
 "auth token") test -z "$GH_TOKEN" && test "$5" = "--user" && echo "$6" ;;
 "api user") printf %s "$GH_TOKEN" ;;
 *) exit 3 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	if err := addProfile("one", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := addProfile("two", "bob"); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool, 2)
	for alias, login := range map[string]string{"one": "alice", "two": "bob"} {
		go func() {
			cmd := exec.Command(os.Args[0], "-test.run=^TestConcurrentProfiles$")
			cmd.Env = append(os.Environ(), "PLUSGH_TEST_CHILD=1", "TEST_ALIAS="+alias)
			b, err := cmd.Output()
			done <- err == nil && string(b) == login
		}()
	}
	a, b := <-done, <-done
	if !a || !b {
		t.Fatal("incorrect account selection")
	}
}
