package cli

import (
	"errors"
	"fmt"
	"os"

	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

func Run(args []string) error {
	c, err := parseCommand(args)
	if err != nil {
		return err
	}
	switch c.action {
	case showHelp:
		fmt.Println(Help)
		return nil
	case offline:
		return gh.Exec(c.args, "")
	case manage:
		return profileCommand(c.args)
	case attach:
		if err := profile.Bind(c.args[0]); err != nil {
			return err
		}
		fmt.Println("Bound to", c.args[0])
		return nil
	case detach:
		if err := profile.Unbind(); err != nil {
			return err
		}
		fmt.Println("Checkout unbound")
		return nil
	case diagnoseAll:
		return doctorAll()
	}
	var branch, login string
	if c.name == "" {
		var lookup *string
		if c.action == branchRuns {
			lookup = &branch
		}
		c.name, login, err = profile.ResolveBinding(lookup)
	} else {
		login, err = profile.Login(c.name)
	}
	if err != nil {
		return err
	}
	if c.name == "" {
		return errors.New("no profile selected; run ghplus init NAME or pass --profile NAME")
	}
	switch c.action {
	case who:
		fmt.Printf("%s → github.com/%s\n", c.name, login)
		return nil
	case diagnose:
		return doctor(c.name, login)
	case branchRuns:
		c.args, err = branchView(branch, c.json)
		if err != nil {
			return err
		}
	}
	token, err := account(login)
	if err != nil {
		return err
	}
	if c.action == runJobs {
		return gh.WriteRunDetail(os.Stdout, c.args[1], token)
	}
	return gh.Exec(c.args, token)
}
