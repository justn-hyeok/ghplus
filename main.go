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
  plusgh whoami                     Show local profile and login (offline)
  plusgh doctor                     Verify the login with GitHub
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
		if err := checkAvailable(args[1]); err != nil {
			return err
		}
		login := ""
		if len(args) == 3 {
			login = args[2]
			if !validLogin(login) {
				return errors.New("invalid GitHub login")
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

func infoCommand(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	if args[0] == "help" || (len(args) == 1 && (args[0] == "version" || args[0] == "--version")) {
		return args
	}
	if len(args) >= 2 && args[0] == "config" && (args[1] == "get" || args[1] == "list") {
		return args
	}
	last := args[len(args)-1]
	if last != "-h" && last != "--help" {
		return nil
	}
	// Never forward an arbitrary command without its profile when a flag value looks like help.
	for _, word := range args[:len(args)-1] {
		if strings.HasPrefix(word, "-") {
			return nil
		}
	}
	return append([]string{"help"}, args[:len(args)-1]...)
}

func execGH(args []string, token string) error {
	c := gh(args...)
	if c.Err != nil {
		return c.Err
	}
	if token != "" {
		c.Env = append(c.Env, "GH_TOKEN="+token)
	}
	return syscall.Exec(c.Path, c.Args, c.Env)
}

func run(args []string) error {
	name := ""
	if len(args) > 0 && args[0] == "--profile" {
		if len(args) < 2 || args[1] == "" {
			return errors.New("expected profile name")
		}
		name, args = args[1], args[2:]
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Println(help)
		return nil
	}
	if info := infoCommand(args); info != nil {
		if info[0] == "help" && len(info) > 1 {
			switch info[1] {
			case "profile", "init", "use", "whoami", "doctor", "ci", "mine", "inbox":
				fmt.Println(help)
				return nil
			}
		}
		return execGH(info, "")
	}
	if name == "" && len(args) > 0 {
		switch args[0] {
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
	login, err := profileLogin(name)
	if err != nil {
		return err
	}
	if len(args) == 1 && args[0] == "whoami" {
		fmt.Printf("%s → github.com/%s\n", name, login)
		return nil
	}
	id := detailID(args)
	doctor := len(args) == 1 && args[0] == "doctor"
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	} else if id == "" {
		args, err = view(args)
		if err != nil {
			return err
		}
	}
	if len(args) > 0 && args[0] == "auth" {
		return errors.New("manage authentication directly with gh auth")
	}
	token, err := account(login)
	if err != nil {
		return err
	}
	if id != "" {
		return writeRunDetail(os.Stdout, id, token)
	}
	if doctor {
		actual, err := identity(token)
		if err != nil {
			return err
		}
		if !strings.EqualFold(actual, login) {
			return errors.New("GitHub login mismatch")
		}
		fmt.Printf("%s → github.com/%s\n", name, actual)
		path, _ := exec.LookPath("gh")
		fmt.Println("gh:", path, "· authenticated · API reachable")
		return nil
	}
	return execGH(args, token)
}
