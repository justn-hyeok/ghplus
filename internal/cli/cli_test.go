package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

// Exercise the CLI against a real checkout without using the developer's gh login.
func TestCheckoutCommands(t *testing.T) {
	dir := checkoutDir(t)
	output, err := os.CreateTemp(dir, "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	original := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = original }()
	check := func(input, want string) {
		t.Helper()
		err := Run(strings.Fields(input))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Fatalf("%s: got %v, expected %q", input, err, want)
		}
	}
	if err := Run([]string{"--version"}); !errors.Is(err, exec.ErrNotFound) {
		t.Fatal("missing gh:", err)
	}
	check("profile list", "")
	check("doctor --all", "no profiles")
	check("profile remove missing", "unknown profile")
	check("use missing", "unknown profile")
	check("unbind", "inside a Git repository")
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	check("init home", "inside a Git repository")
	check("profile rename home private", "")
	check("profile list", "")
	check("whoami", "no profile selected")
	if out, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	check("init private", "")
	check("whoami", "")
	check("ci --json", "no saved")
	check("doctor", "no saved")
	check("unbind", "")
	check("whoami", "no profile selected")
	check("use private", "")
	fake := `#!/bin/sh
case "$1 $2" in
 "auth token") echo "$6" ;;
 "api user")
  case "$GH_TOKEN" in
   broken) echo 'invalid JSON' ;;
   *) echo '{"login":"alice","id":42}' ;;
  esac ;;
 "run view") test "$3" = 42 && echo '{"databaseId":42}' ;;
 "api "*/42/jobs*) echo '[{"databaseId":17}]' ;;
 *) exit 1 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	check("profile add other bob", "login mismatch")
	check("profile add bad broken", "cannot verify")
	if got, err := profile.List(); err != nil || got != "private\talice\n" {
		t.Fatal(got, err)
	}
	t.Setenv("GIT_AUTHOR_NAME", "Example")
	t.Setenv("GIT_AUTHOR_EMAIL", "42+alice@users.noreply.github.com")
	check("doctor", "")
	check("doctor --all", "")
	check("ci 42 --json", "")
	got, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"private\talice", "private → github.com/alice", "Git author: matches", "alice · authenticated", `"jobs":[{"databaseId":17}]`} {
		if !strings.Contains(string(got), expected) {
			t.Errorf("missing %q in CLI output", expected)
		}
	}
	if strings.Contains(string(got), "@users.noreply.github.com") {
		t.Error("doctor printed the author address")
	}
	check("profile remove private", "")
	if err := profile.Add("broken", "broken"); err != nil {
		t.Fatal(err)
	}
	check("--profile broken doctor", "cannot verify")
	check("whoami", "no profile selected")
}

func TestInvalidCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, input := range []string{"unbind extra", "init", "use a b", "whoami extra", "profile rename a", "profile remove"} {
		if err := Run(strings.Fields(input)); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("%s: %v", input, err)
		}
	}
}

func TestGitDiscoveryFailures(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := profile.Add("work", "alice"); err != nil {
		t.Fatal(err)
	}
	// A truncated rev-parse response must not be mistaken for a usable checkout.
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\necho /incomplete\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"init work", "unbind", "profile remove work"} {
		if err := Run(strings.Fields(input)); err == nil || !strings.Contains(err.Error(), "invalid Git paths") {
			t.Errorf("%s: %v", input, err)
		}
	}
	if got, err := profile.Login("work"); err != nil || got != "alice" {
		t.Fatal("lost profile after Git error", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"--profile", "work", "ci"}); err == nil || !strings.Contains(err.Error(), "checked-out branch") {
		t.Fatal("missing branch", err)
	}
}

func checkoutDir(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(git, filepath.Join(dir, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return dir
}

func BenchmarkLocalContext(b *testing.B) {
	checkoutDir(b)
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		b.Fatal(err)
	}
	if err := profile.Add("home", "alice"); err != nil {
		b.Fatal(err)
	}
	if err := profile.Bind("home"); err != nil {
		b.Fatal(err)
	}
	c, err := parseCommand([]string{"context", "--local"})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := query(c)
		if err != nil || result.(object)["login"] != "alice" {
			b.Fatal(result, err)
		}
	}
}
