package cli

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"ghplus/internal/profile"
)

func TestExecFailure(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\necho dummy\n"), 0700); err != nil {
		t.Fatal(err)
	}
	// A NUL makes exec fail without replacing the test process.
	if err := Run([]string{"--profile", "home", "api", "bad\x00arg"}); !errors.Is(err, syscall.EINVAL) {
		t.Fatal(err)
	}
}

func TestConcurrentRegistration(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := profile.Add("existing", "eve"); err != nil {
		t.Fatal(err)
	}
	fake := `#!/bin/sh
echo bob > "$XDG_CONFIG_HOME/ghplus/profiles/home"
echo '{"login":"alice"}'`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	if err := profileCommand([]string{"add", "home"}); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if got, err := profile.Login("home"); err != nil || got != "bob" {
		t.Fatal(got, err)
	}
}
