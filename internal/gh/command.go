package gh

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func command(token string, args ...string) *exec.Cmd {
	c := exec.Command("gh", args...)
	env := os.Environ()
	c.Env = make([]string, 0, len(env)+3)
	for _, s := range env {
		key, _, _ := strings.Cut(s, "=")
		switch key {
		case "GH_TOKEN", "GITHUB_TOKEN", "GH_HOST", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN":
			continue
		}
		c.Env = append(c.Env, s)
	}
	c.Env = append(c.Env, "GH_HOST=github.com")
	if token != "" {
		c.Env = append(c.Env, "GH_TOKEN="+token)
	}
	return c
}

// AuthenticatedCommand is for non-interactive queries. Forwarded commands keep their prompt settings.
func AuthenticatedCommand(token string, args ...string) *exec.Cmd {
	c := command(token, args...)
	c.Env = append(c.Env, "GH_PROMPT_DISABLED=1")
	return c
}

func Exec(args []string, token string) error {
	c := command(token, args...)
	if c.Err != nil {
		return c.Err
	}
	return syscall.Exec(c.Path, c.Args, c.Env)
}
