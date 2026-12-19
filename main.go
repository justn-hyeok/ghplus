package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ghplus:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	c, err := parseCommand(args)
	if err != nil {
		return err
	}
	switch c.action {
	case showHelp:
		fmt.Println(help)
		return nil
	case offline:
		return execGH(c.args, "")
	case manage:
		return profile(c.args)
	case attach:
		if err := bind(c.args[0]); err != nil {
			return err
		}
		fmt.Println("Bound to", c.args[0])
		return nil
	case detach:
		if err := unbind(); err != nil {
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
		c.name, login, err = resolveBinding(lookup)
	} else {
		login, err = profileLogin(c.name)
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
		return writeRunDetail(os.Stdout, c.args[1], token)
	}
	return execGH(c.args, token)
}
