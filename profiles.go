package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var profileName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$")
var githubLogin = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}$")

func profileDir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(base) {
		return "", errors.New("profile directory must be absolute")
	}
	return filepath.Join(base, "plusgh", "profiles"), nil
}

func profiles() (map[string]string, error) {
	result := map[string]string{}
	dir, err := profileDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if !profileName.MatchString(name) || !entry.Type().IsRegular() {
			return nil, fmt.Errorf("invalid profile file %q", name)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		login := strings.TrimSuffix(string(data), "\n")
		if !githubLogin.MatchString(login) {
			return nil, fmt.Errorf("invalid login in profile %q", name)
		}
		result[name] = login
	}
	return result, nil
}

func addProfile(name, login string) error {
	if !profileName.MatchString(name) || !githubLogin.MatchString(login) {
		return errors.New("invalid profile name or GitHub login")
	}
	dir, err := profileDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return saveAlias(filepath.Join(dir, name), login, false)
}

func saveAlias(path, value string, replace bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".plusgh-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(value + "\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if replace {
		return os.Rename(f.Name(), path)
	}
	return os.Link(f.Name(), path)
}

func repoPaths() (root, gitDir string, err error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel", "--absolute-git-dir")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && bytes.Contains(e.Stderr, []byte("not a git repository")) {
			return "", "", nil
		}
		return "", "", fmt.Errorf("cannot locate Git repository: %w", err)
	}
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(paths) != 2 {
		return "", "", errors.New("invalid Git paths")
	}
	return paths[0], paths[1], nil
}

func readAlias(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 65 {
		return "", fmt.Errorf("unsafe profile file %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(string(data), "\n")
	if !profileName.MatchString(name) {
		return "", fmt.Errorf("invalid profile file %s", path)
	}
	return name, nil
}

func bound() (string, error) {
	root, dir, err := repoPaths()
	if err != nil || root == "" {
		return "", err
	}
	name, err := readAlias(filepath.Join(root, ".plusgh"))
	if err != nil {
		return "", err
	}
	trusted, err := readAlias(filepath.Join(dir, "plusgh-profile"))
	if err != nil {
		return "", err
	}
	if name != trusted {
		return "", errors.New("unconfirmed .plusgh binding, run plusgh use PROFILE")
	}
	return name, nil
}

func bind(name string) error {
	all, err := profiles()
	if err != nil {
		return err
	}
	if all[name] == "" {
		return fmt.Errorf("unknown profile %q", name)
	}
	root, dir, err := repoPaths()
	if err != nil {
		return err
	}
	if root == "" {
		return errors.New("run inside a Git repository")
	}
	path := filepath.Join(root, ".plusgh")
	trust := filepath.Join(dir, "plusgh-profile")
	old, err := readAlias(path)
	if err != nil {
		return err
	}
	trusted, err := readAlias(trust)
	if err != nil {
		return err
	}
	if old != "" && old != name && old != trusted {
		return errors.New("refusing to replace unrelated .plusgh")
	}
	if old != name {
		if err = excludeBinding(root); err != nil {
			return err
		}
		if err = saveAlias(path, name, old != ""); err != nil {
			return err
		}
	}
	return saveAlias(trust, name, true)
}

func excludeBinding(root string) error {
	data, err := exec.Command("git", "-C", root, "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		return err
	}
	path := strings.TrimSuffix(string(data), "\n")
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("unsafe Git exclude file")
	}
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if strings.Contains("\n"+string(existing)+"\n", "\n/.plusgh\n") {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString("\n/.plusgh\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
