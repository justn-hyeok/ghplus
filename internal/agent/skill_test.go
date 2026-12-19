package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstall(t *testing.T) {
	t.Setenv("HOME", "")
	if _, err := Install("agents"); err == nil {
		t.Fatal("no home")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, target := range []string{"agents", "claude", "codex"} {
		path, err := Install(target)
		if err != nil || path != filepath.Join(home, "."+target, "skills", "ghplus", "SKILL.md") {
			t.Fatal(path, err)
		}
		if _, err := Install(target); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("custom"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Install(target); err == nil {
			t.Fatal("overwrote custom skill")
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != "custom" {
			t.Fatal(string(got), err)
		}
	}
}
