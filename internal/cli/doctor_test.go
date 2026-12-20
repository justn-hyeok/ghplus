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
 *) exit 1 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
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
