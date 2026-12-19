package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ghplus/internal/git"
)

func readBinding(path string) (name, login string, err error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 166 {
		return "", "", fmt.Errorf("unsafe binding file %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	name, login, pinned := strings.Cut(strings.TrimSuffix(string(data), "\n"), "\t")
	if !ValidName(name) || (pinned && !ValidLogin(login)) {
		return "", "", fmt.Errorf("invalid binding file %s", path)
	}
	return name, login, nil
}

func localBindingName() (string, error) {
	_, dir, err := git.RepoPaths(nil)
	if err != nil || dir == "" {
		return "", err
	}
	name, _, err := readBinding(filepath.Join(dir, "ghplus-profile"))
	return name, err
}

func binding(branch *string) (string, string, error) {
	root, dir, err := git.RepoPaths(branch)
	if err != nil || root == "" {
		return "", "", err
	}
	name, pinned, err := readBinding(filepath.Join(dir, "ghplus-profile"))
	if err != nil || pinned != "" {
		return name, pinned, err
	}
	// Legacy bindings recorded only a name. A shared hint alone never selects an account.
	hint, login, err := readBinding(filepath.Join(root, ".ghplus"))
	if err != nil {
		return "", "", err
	}
	if login != "" || (hint != "" && hint != name) {
		return "", "", errors.New("unconfirmed .ghplus hint, run ghplus use PROFILE")
	}
	return name, "", nil
}

func ResolveBinding(branch *string) (string, string, error) {
	name, pinned, err := binding(branch)
	if err != nil || name == "" {
		return "", "", err
	}
	login, err := bindingLogin(name, pinned == "")
	if err != nil {
		return "", "", err
	}
	if pinned != "" && !strings.EqualFold(pinned, login) {
		return "", "", fmt.Errorf("%w for %q; confirm with ghplus use %s", ErrMismatch, name, name)
	}
	return name, login, nil
}

func Bind(name string) error {
	login, err := Login(name)
	if err != nil {
		return err
	}
	_, dir, err := git.RepoPaths(nil)
	if err != nil {
		return err
	}
	if dir == "" {
		return errors.New("run inside a Git repository")
	}
	path := filepath.Join(dir, "ghplus-profile")
	old, pinned, err := readBinding(path)
	if err != nil {
		return err
	}
	if name == old && login == pinned {
		return nil
	}
	return saveAlias(path, name+"\t"+login, old != "")
}

func Unbind() error {
	_, dir, err := git.RepoPaths(nil)
	if err != nil {
		return err
	}
	if dir == "" {
		return errors.New("run inside a Git repository")
	}
	path := filepath.Join(dir, "ghplus-profile")
	old, _, err := readBinding(path)
	if err != nil || old == "" {
		return err
	}
	return os.Remove(path)
}
