package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/auth"
	"ghplus/internal/profile"
)

func TestOriginRoutes(t *testing.T) {
	dir := checkoutDir(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) { t.Helper(); must(exec.Command("git", args...).Run()) }
	run := func(input string) { t.Helper(); must(Run(strings.Fields(input))) }
	check := func(want string) {
		t.Helper()
		c, _ := parseCommand([]string{"whoami", "--json"})
		result, err := query(c)
		if want == "" {
			if !errors.Is(err, errUnbound) {
				t.Fatalf("got %v, %v", result, err)
			}
			return
		}
		must(err)
		if result.(object)["profile"] != want {
			t.Fatal(result, want)
		}
	}
	git("init", "-q")
	must(profile.Add("work", "alice-work"))
	must(profile.Add("home", "alice"))
	git("remote", "add", "origin", "git@github.com:Acme/App.git")
	check("")
	run("profile routes")
	run("profile route acme work")
	check("work")
	run("profile route ACME/app home")
	run("profile routes")
	run("context --local")
	list, err := profile.Routes()
	must(err)
	if list != "acme\twork\talice-work\nacme/app\thome\talice\n" {
		t.Fatal(list)
	}
	check("home")
	for _, url := range []string{
		"https://github.com/ACME/app.git",
		"ssh://git@github.com/acme/app",
		"git@github.com:acme/app/",
	} {
		git("remote", "set-url", "origin", url)
		check("home")
	}
	if err := Run(strings.Fields("--expect-login alice-work whoami")); !errors.Is(err, auth.ErrMismatch) {
		t.Fatal(err)
	}
	run("use work")
	check("work")
	run("--profile home --expect-login alice whoami")
	run("unbind")
	check("home")
	if _, err := os.Stat(".git/ghplus-profile"); !os.IsNotExist(err) {
		t.Fatal("implicit binding persisted")
	}
	run("profile remove home")
	if err := Run([]string{"whoami"}); !errors.Is(err, profile.ErrNotFound) || strings.Contains(ErrorText([]string{"whoami"}, err), "doctor --fix") {
		t.Fatal(err)
	}
	must(profile.Add("home", "other"))
	if err := Run([]string{"whoami"}); !errors.Is(err, profile.ErrMismatch) {
		t.Fatal(err)
	}
	run("profile unroute acme/app")
	check("work")
	git("remote", "set-url", "--add", "origin", "https://github.com/other/app.git")
	check("")
	git("remote", "remove", "origin")
	check("")
	for _, url := range []string{

		"https://github.com/acme/.git",
		"https://github.com.evil.test/acme/app",
		"https://github.com@evil.test/acme/app",
		"https://example@github.com/acme/app",
		"https://github.com/acme/..",
		"https://github.com/acme/app/extra",
		"https://github.com/other/app",
		"https://github.com/acme/app?x",
		"git@github.com:acme2/app.git",
		"https://github.com/acme/app\nhttps://github.com/acme/app",
	} {
		git("config", "remote.origin.url", url)
		check("")
	}
	git("config", "remote.origin.url", "https://github.com/acme/api")
	must(os.WriteFile(".ghplus", []byte("work\n"), 0600))
	if err := Run([]string{"whoami"}); err == nil {
		t.Fatal("unconfirmed hint")
	}
	must(os.Remove(".ghplus"))
	run("profile unroute acme")
	check("")
	for _, input := range []string{"profile route ../foo work", "profile route acme/.. work", "profile route acme missing", "profile route acme", "profile route acme ../x", "profile route a/b/c work"} {
		if err := Run(strings.Fields(input)); err == nil {
			t.Fatal(input)
		}
	}
	routes := filepath.Join(dir, ".config", "ghplus", "routes")
	must(os.WriteFile(filepath.Join(routes, ".tmp"), nil, 0600))
	must(os.WriteFile(filepath.Join(routes, "acme"), []byte("work\n"), 0600))
	for _, input := range []string{"whoami", "profile routes"} {
		if err := Run(strings.Fields(input)); err == nil {
			t.Fatal(input)
		}
	}
	run("profile route acme work")
	check("work")
}
