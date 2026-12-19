package cli

import (
	"os"
	"path/filepath"
	"testing"

	"ghplus/internal/profile"
)

func TestConfigFailures(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(blocked, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, base := range []string{"relative", blocked} {
		t.Setenv("XDG_CONFIG_HOME", base)
		if err := profile.CheckAvailable("home"); err == nil {
			t.Fatal("invalid storage accepted")
		}
		if err := profile.Add("home", "alice"); err == nil {
			t.Fatal("wrote to invalid storage")
		}
		if _, err := profile.Login("home"); err == nil {
			t.Fatal("read from invalid storage")
		}
		if err := Run([]string{"profile", "list"}); err == nil {
			t.Fatal("reported an empty list for inaccessible storage")
		}
		if err := Run([]string{"doctor", "--all"}); err == nil {
			t.Fatal("reported healthy profiles for inaccessible storage")
		}
	}
	if data, err := os.ReadFile(blocked); err != nil || string(data) != "keep" {
		t.Fatal("changed unrelated file")
	}
}
