package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func validProfileName(s string) bool { return len(s) <= 64 && validName(s, "_.-") }
func validLogin(s string) bool       { return len(s) <= 100 && validName(s, "_-") }

func validName(s, punctuation string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' {
			continue
		}
		if i == 0 || strings.IndexByte(punctuation, c) < 0 {
			return false
		}
	}
	return s != ""
}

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
	return filepath.Join(base, "ghplus", "profiles"), nil
}

func profileLogin(name string) (string, error) {
	if !validProfileName(name) {
		return "", fmt.Errorf("invalid profile name %q", name)
	}
	m, err := readProfiles(name)
	if err != nil {
		return "", err
	}
	if m[name] == "" {
		return "", fmt.Errorf("unknown profile %q; run ghplus profile list", name)
	}
	return m[name], nil
}

func profiles() (map[string]string, error) { return readProfiles("") }

func readProfiles(only string) (map[string]string, error) {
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
		// Match the exact spelling even on case-insensitive filesystems.
		if (only != "" && name != only) || strings.HasPrefix(name, ".") {
			continue
		}
		if !validProfileName(name) || !entry.Type().IsRegular() {
			return nil, fmt.Errorf("invalid profile file %q", name)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		login := strings.TrimSuffix(string(data), "\n")
		if !validLogin(login) {
			return nil, fmt.Errorf("invalid login in profile %q", name)
		}
		result[name] = login
	}
	return result, nil
}

func checkAvailable(name string) error {
	if !validProfileName(name) {
		return errors.New("invalid profile name")
	}
	dir, err := profileDir()
	if err != nil {
		return err
	}
	_, err = os.Lstat(filepath.Join(dir, name))
	if err == nil {
		return fmt.Errorf("profile %q already exists", name)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func addProfile(name, login string) error {
	if !validProfileName(name) || !validLogin(login) {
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
	f, err := os.CreateTemp(filepath.Dir(path), ".ghplus-*")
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

func gitCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	// Skip Apple's launcher only when the default toolchain is selected.
	if runtime.GOOS == "darwin" && cmd.Path == "/usr/bin/git" && os.Getenv("DEVELOPER_DIR") == "" && os.Getenv("TOOLCHAINS") == "" {
		if path, err := exec.LookPath("/var/db/xcode_select_link/usr/bin/git"); err == nil {
			cmd.Path = path
		}
	}
	return cmd
}

func repoPaths() (root, gitDir, exclude string, err error) {
	cmd := gitCommand("rev-parse", "--show-toplevel", "--absolute-git-dir", "--git-path", "info/exclude")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && bytes.Contains(e.Stderr, []byte("not a git repository")) {
			return "", "", "", nil
		}
		return "", "", "", fmt.Errorf("cannot locate Git repository: %w", err)
	}
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(paths) != 3 || paths[2] == "" {
		return "", "", "", errors.New("invalid Git paths")
	}
	return paths[0], paths[1], paths[2], nil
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
	if !validProfileName(name) {
		return "", fmt.Errorf("invalid profile file %s", path)
	}
	return name, nil
}

func bound() (string, error) {
	root, dir, _, err := repoPaths()
	if err != nil || root == "" {
		return "", err
	}
	name, err := readAlias(filepath.Join(root, ".ghplus"))
	if err != nil {
		return "", err
	}
	trusted, err := readAlias(filepath.Join(dir, "ghplus-profile"))
	if err != nil {
		return "", err
	}
	if name != trusted {
		return "", errors.New("unconfirmed .ghplus binding, run ghplus use PROFILE")
	}
	return name, nil
}

func bind(name string) error {
	if _, err := profileLogin(name); err != nil {
		return err
	}
	root, dir, exclude, err := repoPaths()
	if err != nil {
		return err
	}
	if root == "" {
		return errors.New("run inside a Git repository")
	}
	path := filepath.Join(root, ".ghplus")
	trust := filepath.Join(dir, "ghplus-profile")
	old, err := readAlias(path)
	if err != nil {
		return err
	}
	trusted, err := readAlias(trust)
	if err != nil {
		return err
	}
	if old != "" && old != name && old != trusted {
		return errors.New("refusing to replace unrelated .ghplus")
	}
	if err = excludeBinding(exclude); err != nil {
		return err
	}
	if old != name {
		if err = saveAlias(path, name, old != ""); err != nil {
			return err
		}
	}
	if trusted == name {
		return nil
	}
	return saveAlias(trust, name, true)
}

func excludeBinding(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("unsafe Git exclude file")
	}
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if strings.Contains("\n"+string(existing)+"\n", "\n/.ghplus\n") {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString("\n/.ghplus\n")
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
