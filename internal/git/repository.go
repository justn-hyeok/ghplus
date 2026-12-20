package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Repository struct{ Root, Dir, Branch string }

func Discover(withBranch bool) (Repository, error) {
	var repo Repository
	cmd := Command("rev-parse", "--show-toplevel", "--absolute-git-dir")
	if withBranch {
		cmd.Args = append(cmd.Args, "--symbolic-full-name", "--verify", "--quiet", "HEAD")
	}
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && bytes.Contains(e.Stderr, []byte("not a git repository")) {
			return Repository{}, nil
		}
		// An unborn HEAD still prints the paths, then --verify --quiet exits 1.
		if !withBranch || e == nil || e.ExitCode() != 1 {
			return Repository{}, fmt.Errorf("cannot locate Git repository: %w", err)
		}
		withBranch = false
	}
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if withBranch && len(paths) == 3 {
		if short, ok := strings.CutPrefix(paths[2], "refs/heads/"); ok {
			repo.Branch = short
		}
		paths = paths[:2]
	}
	if len(paths) != 2 || paths[0] == "" || paths[1] == "" {
		return Repository{}, errors.New("invalid Git paths")
	}
	repo.Root, repo.Dir = paths[0], paths[1]
	return repo, nil
}
