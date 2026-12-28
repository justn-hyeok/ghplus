package cli

import (
	"errors"
	"fmt"
	"os"

	"ghplus/internal/auth"
	"ghplus/internal/profile"
)

func profileCommand(args []string) error {
	if len(args) == 3 && args[0] == "route" && profile.ValidName(args[2]) {
		return profile.SetRoute(args[1], args[2])
	}
	if len(args) == 2 && args[0] == "unroute" {
		return profile.SetRoute(args[1], "")
	}
	if len(args) == 1 && args[0] == "routes" {
		list, err := profile.Routes()
		if err == nil {
			fmt.Print(list)
		}
		return err
	}
	if len(args) == 3 && args[0] == "rename" {
		if !profile.ValidName(args[2]) {
			return errors.New("invalid new profile name")
		}
		return changeProfile(args[1], args[2])
	}
	if len(args) == 2 && args[0] == "remove" {
		return changeProfile(args[1], "")
	}
	if len(args) == 1 && args[0] == "list" {
		list, err := profile.List()
		if err != nil {
			return err
		}
		if list == "" {
			_, err = fmt.Fprintln(os.Stderr, "No profiles registered;", registerHint)
		} else {
			_, err = os.Stdout.WriteString(list)
		}
		return err
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "add" {
		if err := profile.CheckAvailable(args[1]); err != nil {
			return err
		}
		var user auth.User
		var err error
		if len(args) == 3 {
			if !profile.ValidLogin(args[2]) {
				return errors.New("invalid GitHub login")
			}
			user, _, err = auth.Verify(args[2])
		} else {
			user, err = auth.Identity("")
		}
		if err != nil {
			return err
		}
		if err := profile.Add(args[1], user.Login); err != nil {
			return err
		}
		fmt.Printf("%s → %s\n", args[1], user.Login)
		return nil
	}
	return errors.New("usage: ghplus profile route OWNER[/REPO] NAME | unroute OWNER[/REPO] | routes | add NAME [LOGIN] | import [--dry-run] [--json] | list | rename OLD NEW | remove NAME")
}

func changeProfile(old, next string) error {
	if err := profile.Change(old, next); err != nil {
		return err
	}
	if next == "" {
		fmt.Println("Removed profile", old)
	} else {
		fmt.Printf("Renamed %s → %s\n", old, next)
	}
	return nil
}
