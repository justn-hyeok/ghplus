package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func gitCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Path = gitExecutable(runtime.GOOS, cmd.Path, "/var/db/xcode_select_link/usr/bin/git")
	return cmd
}

func gitExecutable(goos, path, developerGit string) string {
	// Skip Apple's launcher only when the default toolchain is selected.
	if goos == "darwin" && path == "/usr/bin/git" && os.Getenv("DEVELOPER_DIR") == "" && os.Getenv("TOOLCHAINS") == "" {
		if selected, err := exec.LookPath(developerGit); err == nil {
			return selected
		}
	}
	return path
}

func repoPaths(branch *string) (root, gitDir string, err error) {
	cmd := gitCommand("rev-parse", "--show-toplevel", "--absolute-git-dir")
	if branch != nil {
		cmd.Args = append(cmd.Args, "--symbolic-full-name", "--verify", "--quiet", "HEAD")
	}
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && bytes.Contains(e.Stderr, []byte("not a git repository")) {
			return "", "", nil
		}
		// An unborn HEAD still prints the paths, then --verify --quiet exits 1.
		if branch == nil || e == nil || e.ExitCode() != 1 {
			return "", "", fmt.Errorf("cannot locate Git repository: %w", err)
		}
		branch = nil
	}
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if branch != nil && len(paths) == 3 {
		if short, ok := strings.CutPrefix(paths[2], "refs/heads/"); ok {
			*branch = short
		}
		paths = paths[:2]
	}
	if len(paths) != 2 || paths[0] == "" || paths[1] == "" {
		return "", "", errors.New("invalid Git paths")
	}
	return paths[0], paths[1], nil
}
