package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"syscall"
)

const help = `plusgh — use a GitHub.com account per repository

  plusgh profile add NAME [LOGIN]   Register an existing gh login (default: active)
  plusgh profile list               Show aliases and logins
  plusgh init NAME | use NAME       Bind this checkout to a profile
  plusgh whoami | doctor            Check the selected account
  plusgh [--profile NAME] [COMMAND] Override the checkout for one command

  (no command)   PR dashboard
  pr NUMBER      PR overview
  ci [RUN_ID]    Branch runs or failed logs
  mine | inbox   My PRs or notifications

Add --json to a shortcut for machine-readable output.
Other commands go to gh. Use -- to bypass shortcuts.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "plusgh:", err)
		os.Exit(1)
	}
}

func gh(args ...string) *exec.Cmd {
	c := exec.Command("gh", args...)
	for _, s := range os.Environ() {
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

func account(login string) (string, error) {
	args := []string{"auth", "token", "--hostname", "github.com"}
	if login != "" {
		args = append(args, "--user", login)
	}
	b, err := gh(args...).Output()
	if err != nil || strings.TrimSpace(string(b)) == "" {
		return "", errors.New("no saved github.com login available for this account; check gh auth status")
	}
	return strings.TrimSpace(string(b)), nil
}

func identity(token string) (string, error) {
	c := gh("api", "user", "--jq", ".login")
	c.Env = append(c.Env, "GH_TOKEN="+token)
	b, err := c.Output()
	if err != nil || len(strings.TrimSpace(string(b))) == 0 {
		return "", errors.New("cannot verify GitHub login; check authentication and network")
	}
	return strings.TrimSpace(string(b)), nil
}

func profile(args []string) error {
	if len(args) == 1 && args[0] == "list" {
		m, err := profiles()
		if err != nil {
			return err
		}
		var names []string
		for n := range m {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Printf("%s\t%s\n", n, m[n])
		}
		return nil
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "add" {
		login := ""
		if len(args) == 3 {
			login = args[2]
			if login == "" {
				return errors.New("empty login")
			}
		}
		t, err := account(login)
		if err != nil {
			return err
		}
		actual, err := identity(t)
		if err != nil {
			return err
		}
		if login != "" && !strings.EqualFold(login, actual) {
			return errors.New("GitHub login mismatch")
		}
		if err := addProfile(args[1], actual); err != nil {
			return err
		}
		fmt.Printf("%s → %s\n", args[1], actual)
		return nil
	}
	return errors.New("usage: plusgh profile add NAME [LOGIN] | profile list")
}

func run(args []string) error {
	name := ""
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			if len(args) == 1 {
				fmt.Println(help)
				return nil
			}
		case "profile":
			return profile(args[1:])
		case "init", "use":
			if len(args) != 2 {
				return errors.New("usage: plusgh use NAME")
			}
			if err := bind(args[1]); err != nil {
				return err
			}
			fmt.Println("Bound to", args[1])
			return nil
		case "--profile":
			if len(args) < 2 || args[1] == "" {
				return errors.New("expected profile name")
			}
			name, args = args[1], args[2:]
		}
	}
	if name == "" {
		var err error
		name, err = bound()
		if err != nil {
			return err
		}
	}
	if name == "" {
		return errors.New("no profile selected; run plusgh init NAME or pass --profile NAME")
	}
	m, err := profiles()
	if err != nil {
		return err
	}
	login := m[name]
	if login == "" {
		return fmt.Errorf("unknown profile %q; run plusgh profile list", name)
	}
	token, err := account(login)
	if err != nil {
		return err
	}
	if len(args) == 1 && (args[0] == "whoami" || args[0] == "doctor") {
		actual, err := identity(token)
		if err != nil {
			return err
		}
		if !strings.EqualFold(actual, login) {
			return errors.New("GitHub login mismatch")
		}
		fmt.Printf("%s → github.com/%s\n", name, actual)
		if args[0] == "doctor" {
			path, _ := exec.LookPath("gh")
			fmt.Println("gh:", path, "· authenticated · API reachable")
		}
		return nil
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	} else {
		args, err = view(args)
		if err != nil {
			return err
		}
	}
	if len(args) > 0 && args[0] == "auth" {
		return errors.New("manage authentication directly with gh auth")
	}
	c := gh(args...)
	if c.Err != nil {
		return c.Err
	}
	return syscall.Exec(c.Path, c.Args, append(c.Env, "GH_TOKEN="+token))
}
