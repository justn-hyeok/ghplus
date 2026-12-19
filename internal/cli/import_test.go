package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ghplus/internal/profile"
)

func TestImportProfiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	fake := `#!/bin/sh
test "$1 $2 $3 $4 $5 $6" = "auth status --hostname github.com --json hosts" || exit 2
printf '%s' "$ACCOUNTS"
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	run := func(flags string, fail bool) {
		t.Helper()
		args := strings.Fields("profile import " + flags)
		err := Run(args)
		if (err != nil) != fail || fail && strings.Contains(flags, "--json") && !json.Valid([]byte(ErrorText(args, err))) {
			t.Fatal(flags, err)
		}
	}
	run("--json --json", true)
	run("--dry-run extra", true)
	for _, data := range []string{"broken", "[]"} {
		t.Setenv("ACCOUNTS", data)
		run("--json", true)
	}
	if err := profile.Add("home", "Alice"); err != nil {
		t.Fatal(err)
	}
	if err := profile.Add("Bob", "other"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACCOUNTS", `[{"login":"alice","state":"success"},{"login":"bob","state":"success"},{"login":"carol","state":"success"},{"login":"CAROL","state":"success"},{"login":"../bad","state":"success"},{"login":"expired","state":"error"},{"login":"`+strings.Repeat("a", 65)+`","state":"success"}]`)
	out, err := os.CreateTemp(dir, "out")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	old := os.Stdout
	defer func() { os.Stdout = old }()
	os.Stdout = out
	run("--json --dry-run", false)
	if _, err := profile.Login("carol"); err == nil {
		t.Fatal("preview wrote a profile")
	}
	run("--json", false)
	run("--dry-run --json", false)
	if _, err := out.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(out)
	for _, status := range []string{"would-import", "imported", "existing"} {
		var rows []importResult
		if err := dec.Decode(&rows); err != nil {
			t.Fatal(err)
		}
		want := []string{"existing", "conflict", status, "existing", "unavailable", "unavailable", "needs-alias"}
		if len(rows) != len(want) || rows[0].Profile != "home" || rows[4].Login != "" {
			t.Fatal(rows)
		}
		for i, s := range want {
			if rows[i].Status != s {
				t.Fatal(rows)
			}
		}
	}
	run("", false)
	if list, err := profile.List(); err != nil || list != "Bob\tother\ncarol\tcarol\nhome\tAlice\n" {
		t.Fatal(list, err)
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	run("", true)
	t.Setenv("XDG_CONFIG_HOME", dir)
	path := filepath.Join(dir, "ghplus", "profiles")
	if err := os.Chmod(path, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(path, 0700)
	t.Setenv("ACCOUNTS", `[{"login":"new","state":"success"}]`)
	run("--json", true)
}
