package cli

import (
	"ghplus/internal/profile"
	"os"
	"path/filepath"
	"testing"
)

func TestHeadRuns(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	const sha = "0123456789012345678901234567890123456789"
	t.Setenv("SHA", sha)
	for name, body := range map[string]string{"git": "echo $SHA", "gh": `case "$1 $2" in
 "auth token") echo alice ;;
 "api repos/{owner}/{repo}/actions/runs?head_sha=$SHA&per_page=100&exclude_pull_requests=true") test "$3 $4" = "--paginate --slurp" || exit 1; echo "$DATA";;
 *) exit 1;;
esac`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	c, err := parseCommand([]string{"--profile", "home", "ci", "--head"})
	if err != nil || !c.json {
		t.Fatal(c, err)
	}
	t.Setenv("DATA", `[{"total_count":6,"workflow_runs":[{"id":1,"status":"completed","conclusion":"success"},{"id":2,"status":"completed","conclusion":"failure"}]},{"workflow_runs":[{"id":3,"status":"queued"},{"id":4,"status":"completed","conclusion":"cancelled"},{"id":5,"status":"completed","conclusion":"startup_failure"}]}]`)
	v, err := query(c)
	if err != nil {
		t.Fatal(err)
	}
	got := v.(object)
	counts := got["counts"].(map[string]int)
	if got["sha"] != sha || got["incomplete"] != true || counts["success"] != 1 || counts["failure"] != 2 || counts["pending"] != 1 || counts["other"] != 1 {
		t.Fatal(got)
	}
	for _, data := range []string{"invalid", "[]", "[{}]", `[{"workflow_runs":[{}]}]`} {
		t.Setenv("DATA", data)
		if _, err := query(c); err == nil {
			t.Fatal(data)
		}
	}
	t.Setenv("SHA", "missing")
	if _, err := query(c); err == nil {
		t.Fatal("accepted invalid SHA")
	}
}
