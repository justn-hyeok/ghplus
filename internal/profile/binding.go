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
	repo, err := git.Discover(false)
	dir := repo.Dir
	if err != nil || dir == "" {
		return "", err
	}
	name, _, err := readBinding(filepath.Join(dir, "ghplus-profile"))
	return name, err
}

func unpinnedBinding(root, name string) (string, string, error) {
	// Legacy bindings recorded only a name. A shared hint alone never selects an account.
	hint, login, err := readBinding(filepath.Join(root, ".ghplus"))
	if err != nil {
		return "", "", err
	}
	if login != "" || (hint != "" && hint != name) {
		return "", "", errors.New("unconfirmed .ghplus hint, run ghplus use PROFILE")
	}
	if name == "" {
		return routedBinding()
	}
	return name, "", nil
}

// StaleBindingError distinguishes a worktree pin from an origin rule.
type StaleBindingError struct {
	error
	Name string
}

func (e StaleBindingError) Unwrap() error { return e.error }

func ResolveBinding(repo *git.Repository) (string, string, error) {
	if repo == nil {
		current, err := git.Discover(false)
		if err != nil || current.Root == "" {
			return "", "", err
		}
		repo = &current
	}
	name, pinned, err := readBinding(filepath.Join(repo.Dir, "ghplus-profile"))
	localPin := pinned != ""
	if err == nil && !localPin {
		name, pinned, err = unpinnedBinding(repo.Root, name)
	}
	if err != nil || name == "" {
		return "", "", err
	}
	login, err := bindingLogin(name, pinned == "")
	if err == nil && pinned != "" && !strings.EqualFold(pinned, login) {
		err = fmt.Errorf("%w for %q; confirm with ghplus use %s", ErrMismatch, name, name)
	}
	if err != nil {
		if localPin && (errors.Is(err, ErrNotFound) || errors.Is(err, ErrMismatch)) {
			err = StaleBindingError{err, name}
		}
		return "", "", err
	}
	return name, login, nil
}

var ErrNoRepo = errors.New("run inside a Git repository")
var ErrNoPin = errors.New("no pinned login to repair; select a profile explicitly")
var ErrAmbiguous = errors.New("multiple aliases match the pinned login; select one explicitly")

type BindingChange struct {
	Previous      string `json:"previousProfile,omitempty"`
	PreviousLogin string `json:"previousLogin,omitempty"`
	WouldChange   bool   `json:"wouldChange"`
	Profile       string `json:"profile"`
	Login         string `json:"login"`
	DryRun        bool   `json:"dryRun"`
	Changed       bool   `json:"changed"`
}

func Bind(name string) error {
	_, err := Switch(name, false)
	return err
}

func Switch(name string, dryRun bool) (BindingChange, error) {
	login, err := Login(name)
	if err != nil {
		return BindingChange{}, err
	}
	return updateBinding(BindingChange{Profile: name, Login: login, DryRun: dryRun})
}

func Repair(dryRun bool) (BindingChange, error) {
	return updateBinding(BindingChange{DryRun: dryRun})
}

func updateBinding(change BindingChange) (BindingChange, error) {
	repo, err := git.Discover(false)
	dir := repo.Dir
	if err != nil {
		return change, err
	}
	if dir == "" {
		return change, ErrNoRepo
	}
	path := filepath.Join(dir, "ghplus-profile")
	old, pinned, err := readBinding(path)
	if err != nil {
		return change, err
	}
	change.Previous, change.PreviousLogin = old, pinned
	if change.Profile == "" {
		if pinned == "" {
			return change, ErrNoPin
		}
		change.Profile, change.Login, err = matchingAlias(old, pinned)
		if err != nil {
			return change, err
		}
	}
	change.WouldChange = old != change.Profile || pinned != change.Login
	if !change.DryRun && change.WouldChange {
		err = saveAlias(path, change.Profile+"\t"+change.Login, old != "")
		change.Changed = err == nil
	}
	return change, err
}

// Never infer an account from a repository hint or the active gh login.
func matchingAlias(old, pinned string) (string, string, error) {
	login, err := Login(old)
	if err == nil && strings.EqualFold(login, pinned) {
		return old, login, nil
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", "", err
	}
	var match string
	err = Each(func(name, current string, err error) error {
		if strings.EqualFold(current, pinned) {
			if match != "" {
				return ErrAmbiguous
			}
			match, login = name, current
		}
		return err
	})
	if err == nil && match == "" {
		err = fmt.Errorf("%w for pinned login %q", ErrNotFound, pinned)
	}
	return match, login, err
}

func Unbind() error {
	repo, err := git.Discover(false)
	dir := repo.Dir
	if err != nil {
		return err
	}
	if dir == "" {
		return ErrNoRepo
	}
	path := filepath.Join(dir, "ghplus-profile")
	old, _, err := readBinding(path)
	if err != nil || old == "" {
		return err
	}
	return os.Remove(path)
}
