package ci

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCIBranch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\necho 'fix/a+b&c'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := BranchArgs("", true)
	if err != nil || len(got) != 4 || got[0] != "api" || got[1] != "repos/{owner}/{repo}/actions/runs?per_page=20&exclude_pull_requests=true&branch=fix%2Fa%2Bb%26c" || got[2] != "--jq" {
		t.Fatal(got, err)
	}
	got, err = BranchArgs("", false)
	if err != nil || !slices.Equal(got, []string{"run", "list", "--branch", "fix/a+b&c"}) {
		t.Fatal(got, err)
	}
}
