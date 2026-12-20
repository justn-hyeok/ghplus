package cli

import (
	"os"
	"path/filepath"
	"testing"

	"ghplus/internal/profile"
)

func TestReviewQuery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	data, err := os.ReadFile("../pr/testdata/review.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SNAPSHOT", string(data))
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	fake := `#!/bin/sh
case "$1 $2" in
 "auth token") echo alice ;;
 "api graphql") test "$GH_TOKEN" = alice || exit 2; echo "$SNAPSHOT" ;;
 *) exit 1 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"ready", "42"}, {"pr", "42", "--review"}} {
		c, err := parseCommand(append([]string{"--profile", "home"}, args...))
		if err != nil || !c.json {
			t.Fatal(c, err)
		}
		v, err := query(c)
		if err != nil {
			t.Fatal(err)
		}
		got := v.(object)
		_, details := got["files"]
		if got["ready"] != true || got["approvals"] != 1 || details != (args[0] == "pr") {
			t.Fatal(got)
		}
	}
}
