package profile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var ErrNotFound = errors.New("unknown profile")
var ErrMismatch = errors.New("login changed")

func ValidName(s string) bool  { return len(s) <= 64 && validName(s, "_.-") }
func ValidLogin(s string) bool { return len(s) <= 100 && validName(s, "_-") }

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

func Login(name string) (string, error) {
	return bindingLogin(name, false)
}

func bindingLogin(name string, legacy bool) (string, error) {
	dir, err := profileDir()
	if err != nil {
		return "", err
	}
	return lookupLogin(dir, name, legacy)
}

func lookupLogin(dir, name string, legacy bool) (string, error) {
	if !ValidName(name) {
		return "", fmt.Errorf("invalid profile name %q", name)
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
				return readLogin(path, info.Mode(), legacy)
			}
		}
	}
	return "", fmt.Errorf("%w %q; run ghplus profile list", ErrNotFound, name)
}

func readLogin(path string, mode os.FileMode, legacy bool) (string, error) {
	name := filepath.Base(path)
	if !ValidName(name) || !mode.IsRegular() {
		return "", fmt.Errorf("invalid profile file %q", name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	login, versioned := strings.CutPrefix(strings.TrimSuffix(string(data), "\n"), "v1\t")
	// An alias-only binding predates versioned registrations and cannot confirm a reused name.
	if legacy && versioned {
		return "", fmt.Errorf("confirm this account with ghplus use %s", name)
	}
	if !ValidLogin(login) {
		return "", fmt.Errorf("invalid login in profile %q", name)
	}
	return login, nil
}

func Each(visit func(name, login string, err error) error) error {
	dir, err := profileDir()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		login, err := readLogin(filepath.Join(dir, name), entry.Type(), false)
		if err := visit(name, login, err); err != nil {
			return err
		}
	}
	return nil
}

func List() (string, error) {
	var result strings.Builder
	err := Each(func(name, login string, err error) error {
		if err != nil {
			return err
		}
		result.WriteString(name + "\t" + login + "\n")
		return nil
	})
	if err != nil {
		return "", err
	}
	return result.String(), nil
}

func CheckAvailable(name string) error {
	if !ValidName(name) {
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

func Add(name, login string) error {
	if !ValidName(name) || !ValidLogin(login) {
		return errors.New("invalid profile name or GitHub login")
	}
	dir, err := profileDir()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return saveAlias(filepath.Join(dir, name), "v1\t"+login, false)
}

func saveAlias(path, value string, replace bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".ghplus-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	return publishAlias(f, path, value, replace)
}

type aliasFile interface {
	io.StringWriter
	io.Closer
	Name() string
}

func publishAlias(f aliasFile, path, value string, replace bool) error {
	_, err := f.WriteString(value + "\n")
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
