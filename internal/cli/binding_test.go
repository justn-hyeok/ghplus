package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

func TestAgentBindingChanges(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cwd, err := os.Getwd()
	must(err)
	must(os.Chdir(dir))
	defer os.Chdir(cwd)
	out, err := os.CreateTemp(dir, "out")
	must(err)
	defer out.Close()
	original := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = original }()
	run := func(input, want string) {
		t.Helper()
		args := strings.Fields(input)
		must(out.Truncate(0))
		_, err := out.Seek(0, 0)
		must(err)
		err = Run(args)
		b, readErr := os.ReadFile(out.Name())
		must(readErr)
		if err != nil {
			if len(b) != 0 {
				t.Fatal("stdout on error", input)
			}
			b = []byte(ErrorText(args, err))
		}
		if strings.Contains(input, "--json") && !json.Valid(b) || !strings.Contains(string(b), want) {
			t.Fatalf("%s => %s", input, b)
		}
	}
	must(profile.Add("home", "alice"))
	run("switch home --json", "NOT_IN_REPOSITORY")
	must(exec.Command("git", "init", "-q").Run())
	run("switch home --dry-run --json", `"wouldChange":true`)
	run("doctor --fix --json", "PROFILE_NOT_PINNED")
	run("switch home --json", `"changed":true`)
	run("switch home --json", `"changed":false`)
	run("doctor --fix --json", `"wouldChange":false`)
	aliases := filepath.Join(dir, "ghplus", "profiles")
	must(os.Remove(filepath.Join(aliases, "home")))
	run("whoami", "ghplus doctor --fix --dry-run --json")
	run("whoami --json", "PROFILE_NOT_FOUND")
	run("doctor --fix --dry-run --json", "PROFILE_NOT_FOUND")
	run("doctor --fix --json", "PROFILE_NOT_FOUND")
	must(profile.Add("home", "bob"))
	run("whoami", "ghplus doctor --fix --dry-run --json")
	must(profile.Add("new", "Alice"))
	must(profile.Add("extra", "alice"))
	run("doctor --fix --json", "PROFILE_AMBIGUOUS")
	must(os.Remove(filepath.Join(aliases, "extra")))
	run("doctor --fix --dry-run --json", `"changed":false`)
	run("doctor --json --fix --dry-run", `"profile":"new"`)
	run("whoami --json", "LOGIN_MISMATCH")
	run("doctor --fix --dry-run", "Preview: new")
	run("doctor --fix --json", `"changed":true`)
	run("whoami --json", `"login":"Alice"`)
	must(os.WriteFile(filepath.Join(aliases, "new"), []byte("bad login"), 0600))
	run("doctor --fix --json", "invalid login")
}
