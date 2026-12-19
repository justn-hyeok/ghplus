package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"ghplus/internal/profile"
)

func profileCommand(args []string) error {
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
		_, err = os.Stdout.WriteString(list)
		return err
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "add" {
		if err := profile.CheckAvailable(args[1]); err != nil {
			return err
		}
		var login, token string
		if len(args) == 3 {
			login = args[2]
			if !profile.ValidLogin(login) {
				return errors.New("invalid GitHub login")
			}
			var err error
			token, err = account(login)
			if err != nil {
				return err
			}
		}
		user, err := identity(token)
		if err != nil {
			return err
		}
		if login != "" && !strings.EqualFold(login, user.Login) {
			return errMismatch
		}
		if err := profile.Add(args[1], user.Login); err != nil {
			return err
		}
		fmt.Printf("%s → %s\n", args[1], user.Login)
		return nil
	}
	return errors.New("usage: ghplus profile add NAME [LOGIN] | profile import [--dry-run] [--json] | profile list | profile rename OLD NEW | profile remove NAME")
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
