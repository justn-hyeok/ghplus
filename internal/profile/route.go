package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ghplus/internal/git"
)

// Only user-created rules can select an account. Never derive a login from a remote.
var targetPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,38}(/[a-zA-Z0-9_.-]{1,100})?$`)
var originPattern = regexp.MustCompile(`^(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)([a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+?)(?:\.git)?/?$`)

func validTarget(target string) bool {
	_, repo, _ := strings.Cut(target, "/")
	return targetPattern.MatchString(target) && repo != "." && repo != ".." && !strings.EqualFold(repo, ".git")
}

func routeDir() (string, error) {
	dir, err := profileDir()
	return filepath.Join(filepath.Dir(dir), "routes"), err
}

func routePath(dir, target string) string {
	return filepath.Join(dir, strings.Replace(strings.ToLower(target), "/", "=", 1))
}

// SetRoute pins the current login. An empty name removes this rule.
func SetRoute(target, name string) error {
	if !validTarget(target) {
		return errors.New("expected GitHub owner or owner/repository")
	}
	dir, err := routeDir()
	if err != nil {
		return err
	}
	path := routePath(dir, target)
	if name == "" {
		return os.Remove(path)
	}
	login, err := Login(name)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return saveAlias(path, name+"\t"+login, true)
}

func readRoute(path string) (string, string, error) {
	name, login, err := readBinding(path)
	if name != "" && login == "" {
		return "", "", errors.New("route has no pinned login")
	}
	return name, login, err
}

func Routes() (string, error) {
	dir, err := routeDir()
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	var out strings.Builder
	for _, entry := range entries {
		target := strings.Replace(entry.Name(), "=", "/", 1)
		if !validTarget(target) {
			continue
		}
		name, login, e := readRoute(filepath.Join(dir, entry.Name()))
		if e != nil {
			return "", e
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", target, name, login)
	}
	return out.String(), err
}

func routedBinding() (string, string, error) {
	dir, err := routeDir()
	if err != nil {
		return "", "", err
	}
	if _, err = os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	data, err := git.Command("remote", "get-url", "--all", "origin").Output()
	if err != nil {
		return "", "", nil
	}
	// Multiple URLs, credentials, custom hosts and local paths fail closed.
	m := originPattern.FindStringSubmatch(strings.TrimSuffix(string(data), "\n"))
	if m == nil || !validTarget(m[1]) {
		return "", "", nil
	}
	owner, _, _ := strings.Cut(m[1], "/")
	name, login, err := readRoute(routePath(dir, m[1]))
	if err != nil || name != "" {
		return name, login, err
	}
	return readRoute(routePath(dir, owner))
}
