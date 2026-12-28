package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"ghplus/internal/agent"
	"ghplus/internal/auth"
	"ghplus/internal/ci"
	"ghplus/internal/gh"
	"ghplus/internal/git"
	"ghplus/internal/profile"
)

func Run(args []string) error {
	c, err := parseCommand(args)
	if err != nil {
		return err
	}
	if c.action == importLogins {
		return importProfiles(len(c.args) > 0, c.json)
	}
	if c.action == attach || c.action == repair {
		var result profile.BindingChange
		if c.action == repair {
			result, err = profile.Repair(c.dryRun)
		} else {
			result, err = profile.Switch(c.args[0], c.dryRun)
		}
		if err != nil {
			return err
		}
		if c.json {
			return json.NewEncoder(os.Stdout).Encode(result)
		}
		if c.dryRun {
			fmt.Printf("Preview: %s → %s\n", result.Profile, result.Login)
		} else {
			fmt.Println("Bound to", result.Profile)
		}
		return nil
	}
	if c.json {
		result, err := query(c)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(result)
	}
	switch c.action {
	case installSkill:
		target := "agents"
		if len(c.args) > 0 {
			target = c.args[0]
		}
		path, err := agent.Install(target)
		if err == nil {
			fmt.Println("Installed", path)
		}
		return err
	case serve:
		return agent.Serve(os.Stdin, os.Stdout, func(args []string) (any, error) {
			cmd, err := parseCommand(args)
			if err == nil {
				cmd.name = c.name
				return query(cmd)
			}
			return nil, err
		}, problem)
	case showHelp:
		if slices.Equal(c.args, []string{"help", "ci"}) {
			fmt.Println(ciHelp)
		} else {
			fmt.Println(Help)
		}
		return nil
	case showVersion:
		fmt.Println("ghplus", agent.Version)
		return nil
	case offline:
		return gh.Exec(c.args, "")
	case manage:
		return profileCommand(c.args)
	case detach:
		if err := profile.Unbind(); err != nil {
			return err
		}
		fmt.Println("Checkout unbound; matching origin defaults still apply")
		return nil
	case diagnoseAll:
		return doctorAll()
	}
	login, branch, err := c.resolve()
	if err != nil {
		return err
	}
	switch c.action {
	case who:
		fmt.Printf("%s → github.com/%s\n", c.name, login)
		return nil
	case diagnose:
		return doctor(c.name, login)
	case branchRuns:
		c.args, err = ci.BranchArgs(branch, c.json)
		if err != nil {
			return err
		}
	}
	token, err := auth.Token(login, c.expected != "")
	if err != nil {
		return err
	}
	return gh.Exec(c.args, token)
}

func (c *command) resolve() (login, branch string, err error) {
	var repo *git.Repository
	context := c.action == inspect || c.action == statusView
	if context || c.action == branchRuns && c.name == "" {
		current, e := git.Discover(true)
		if e != nil {
			return "", "", e
		}
		if current.Root == "" {
			if context {
				return "", "", errRepo
			}
			return "", "", errUnbound
		}
		repo = &current
		branch = current.Branch
	}
	if c.name != "" {
		login, err = profile.Login(c.name)
	} else {
		c.name, login, err = profile.ResolveBinding(repo)
		if err == nil && c.name == "" {
			err = errUnbound
		}
	}
	if err == nil && c.expected != "" && !strings.EqualFold(c.expected, login) {
		err = auth.ErrMismatch
	}
	return
}

var errUnbound = errors.New("no profile selected; run ghplus init NAME or pass --profile NAME")

const registerHint = "run ghplus profile add NAME LOGIN, then ghplus init NAME"

func ErrorText(args []string, err error) string {
	c, parseErr := parseCommand(args)
	if c.json || parseErr != nil && slices.Contains(args, "--json") {
		data, _ := json.Marshal(problem(err))
		return string(data)
	}
	var stale profile.StaleBindingError
	switch {
	case errors.As(err, &stale):
		return fmt.Sprintf("ghplus: profile %q no longer matches this checkout. If renamed, run ghplus doctor --fix --dry-run --json and verify the pinned login before applying any repair.", stale.Name)
	case errors.Is(err, errUnbound):
		return "ghplus: no profile selected; for a new profile, " + registerHint + ". For an existing profile, run ghplus init NAME or pass --profile NAME."
	case c.action == attach && errors.Is(err, profile.ErrNotFound):
		return fmt.Sprintf("ghplus: unknown profile %q; %s or choose an existing alias from ghplus profile list", c.args[0], registerHint)
	}
	return "ghplus: " + err.Error()
}
