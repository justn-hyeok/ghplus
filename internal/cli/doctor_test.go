package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

func TestDoctor(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GH_TOKEN", "ambient")
	fake := `#!/bin/sh
case "$1 $2" in
 "auth token") test -z "$GH_TOKEN" && echo "$6" ;;
 "api user")
  if test "$GH_TOKEN" = wrong; then echo '{"login":"alice"}'
  else echo '{"login":"bob"}'; fi ;;
 "api user/emails") test "$GH_TOKEN" = alice && echo "me@example.org" ;;
 *) exit 1 ;;
esac`
	for name, script := range map[string]string{
		"gh": fake,
		"git": `#!/bin/sh
test "$1 $2" = "var GIT_AUTHOR_IDENT" && echo "Test <$AUTHOR> 123 +0000"`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for email, want := range map[string]string{
		"alice@users.noreply.github.com":    "matches",
		"42+Alice@users.noreply.github.com": "matches",
		"43+alice@users.noreply.github.com": "warning",
		"other@users.noreply.github.com":    "warning",
		"me@example.org":                    "matches",
		"other@example.org":                 "warning",
		"":                                  "unknown",
	} {
		t.Setenv("AUTHOR", email)
		if got, status := authorCheck(githubUser{Login: "alice", ID: 42}, "alice"); status != map[string]string{"matches": "match", "warning": "mismatch", "unknown": "unknown"}[want] || !strings.HasPrefix(got, want) || strings.Contains(got, "@") {
			t.Errorf("expected %s", want)
		}
	}
	t.Setenv("AUTHOR", "42+alice@users.noreply.github.com")
	if got, _ := authorCheck(githubUser{Login: "alice"}, "alice"); !strings.HasPrefix(got, "unknown") {
		t.Fatal("matched a numeric noreply address without verifying the ID")
	}
	t.Setenv("AUTHOR", "me@example.org")
	if got, _ := authorCheck(githubUser{Login: "bob"}, "bob"); !strings.HasPrefix(got, "unknown") {
		t.Fatal("expected unknown when email access denied")
	}
	if got, _ := authorCheck(githubUser{Login: "bob", Email: "me@example.org"}, "bob"); !strings.HasPrefix(got, "matches") {
		t.Fatal(got)
	}
	if err := doctor("first", "wrong"); err == nil {
		t.Fatal("accepted different GitHub login")
	}
	for alias, login := range map[string]string{"first": "wrong", "second": "bob", "third": "wrong"} {
		if err := profile.Add(alias, login); err != nil {
			t.Fatal(err)
		}
	}
	if err := doctorAll(); err == nil || !strings.Contains(err.Error(), "2 of 3") {
		t.Fatal("incomplete profile check", err)
	}
}
