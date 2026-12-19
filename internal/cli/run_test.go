package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

func TestConcurrentProfiles(t *testing.T) {
	if os.Getenv("GHPLUS_TEST_CHILD") == "1" {
		if err := Run([]string{"--profile", os.Getenv("TEST_ALIAS"), "api", "user"}); err != nil {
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
	if err := profile.Add("one", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := profile.Add("two", "bob"); err != nil {
		t.Fatal(err)
	}
	done := make(chan bool, 2)
	for alias, login := range map[string]string{"one": "alice", "two": "bob"} {
		go func() {
			cmd := exec.Command(os.Args[0], "-test.run=^TestConcurrentProfiles$")
			cmd.Env = append(os.Environ(), "GHPLUS_TEST_CHILD=1", "TEST_ALIAS="+alias)
			b, err := cmd.Output()
			done <- err == nil && string(b) == login
		}()
	}
	a, b := <-done, <-done
	if !a || !b {
		t.Fatal("incorrect account selection")
	}
}

func TestRejectBeforeAuthentication(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	marker := filepath.Join(dir, "called")
	t.Setenv("GHPLUS_MARKER", marker)
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n: > \"$GHPLUS_MARKER\"\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := profile.Add("existing", "alice"); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"add existing", "add ../bad", "add new bad.login"} {
		if err := profileCommand(strings.Fields(input)); err == nil {
			t.Fatal(input)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("gh invoked for invalid profile")
	}
}

func TestRegisterActiveLogin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	t.Setenv("GH_TOKEN", "ambient")
	t.Setenv("GITHUB_TOKEN", "ambient")
	fake := `#!/bin/sh
 test "$1 $2" = "api user" && test -z "$GH_TOKEN$GITHUB_TOKEN" && echo '{"login":"alice"}'`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	if err := profileCommand([]string{"add", "test"}); err != nil {
		t.Fatal(err)
	}
	if got, err := profile.Login("test"); err != nil || got != "alice" {
		t.Fatal(got, err)
	}
	if err := profileCommand([]string{"add", "other", "bob"}); err == nil {
		t.Fatal("fell back to active login")
	}
}
