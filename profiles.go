package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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
	dir, err := profileDir()
	if err != nil {
		return "", err
	}
	f, err := os.Open(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err == nil {
		defer f.Close()
		// Match exact spelling on case-insensitive filesystems without sorting all aliases.
		for {
			names, err := f.Readdirnames(64)
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", err
			}
			if slices.Contains(names, name) {
				path := filepath.Join(dir, name)
				info, err := os.Lstat(path)
				if err != nil {
					return "", err
				}
				return readLogin(path, info.Mode())
			}
		}
	}
	return "", fmt.Errorf("unknown profile %q; run ghplus profile list", name)
}

func readLogin(path string, mode os.FileMode) (string, error) {
	name := filepath.Base(path)
	if !validProfileName(name) || !mode.IsRegular() {
		return "", fmt.Errorf("invalid profile file %q", name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	login := strings.TrimSuffix(string(data), "\n")
	if !validLogin(login) {
		return "", fmt.Errorf("invalid login in profile %q", name)
	}
	return login, nil
}

func profiles() (string, error) {
	dir, err := profileDir()
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var result strings.Builder
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		login, err := readLogin(filepath.Join(dir, name), entry.Type())
		if err != nil {
			return "", err
		}
		result.WriteString(name + "\t" + login + "\n")
	}
	return result.String(), nil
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

func repoPaths(branch *string) (root, gitDir, exclude string, err error) {
	cmd := gitCommand("rev-parse", "--show-toplevel", "--absolute-git-dir", "--git-path", "info/exclude")
	if branch != nil {
		cmd.Args = append(cmd.Args, "--symbolic-full-name", "--verify", "--quiet", "HEAD")
	}
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && bytes.Contains(e.Stderr, []byte("not a git repository")) {
			return "", "", "", nil
		}
		// An unborn HEAD still prints the paths, then --verify --quiet exits 1.
		if branch == nil || e == nil || e.ExitCode() != 1 {
			return "", "", "", fmt.Errorf("cannot locate Git repository: %w", err)
		}
		branch = nil
	}
	paths := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if branch != nil && len(paths) == 4 {
		if short, ok := strings.CutPrefix(paths[3], "refs/heads/"); ok {
			*branch = short
		}
		paths = paths[:3]
	}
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

func bound(branch *string) (string, error) {
	root, dir, _, err := repoPaths(branch)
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
	root, dir, exclude, err := repoPaths(nil)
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
