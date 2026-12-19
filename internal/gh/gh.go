package gh

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func Command(args ...string) *exec.Cmd {
	c := exec.Command("gh", args...)
	env := os.Environ()
	c.Env = make([]string, 0, len(env)+2)
	for _, s := range env {
		key, _, _ := strings.Cut(s, "=")
		switch key {
		case "GH_TOKEN", "GITHUB_TOKEN", "GH_HOST", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN":
			continue
		}
		c.Env = append(c.Env, s)
	}
	c.Env = append(c.Env, "GH_HOST=github.com")
	return c
}

func Exec(args []string, token string) error {
	c := Command(args...)
	if c.Err != nil {
		return c.Err
	}
	if token != "" {
		c.Env = append(c.Env, "GH_TOKEN="+token)
	}
	return syscall.Exec(c.Path, c.Args, c.Env)
}
