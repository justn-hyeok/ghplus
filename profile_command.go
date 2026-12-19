package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func profile(args []string) error {
	if len(args) == 3 && args[0] == "rename" {
		if !validProfileName(args[2]) {
			return errors.New("invalid new profile name")
		}
		return changeProfile(args[1], args[2])
	}
	if len(args) == 2 && args[0] == "remove" {
		return changeProfile(args[1], "")
	}
	if len(args) == 1 && args[0] == "list" {
		list, err := profiles()
		if err != nil {
			return err
		}
		_, err = os.Stdout.WriteString(list)
		return err
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "add" {
		if err := checkAvailable(args[1]); err != nil {
			return err
		}
		var login, token string
		if len(args) == 3 {
			login = args[2]
			if !validLogin(login) {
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
			return errors.New("GitHub login mismatch")
		}
		if err := addProfile(args[1], user.Login); err != nil {
			return err
		}
		fmt.Printf("%s → %s\n", args[1], user.Login)
		return nil
	}
	return errors.New("usage: ghplus profile add NAME [LOGIN] | profile list | profile rename OLD NEW | profile remove NAME")
}

func changeProfile(old, next string) error {
	dir, err := profileDir()
	if err != nil {
		return err
	}
	login, err := lookupLogin(dir, old, false)
	if err != nil {
		return err
	}
	current, err := localBindingName()
	if err != nil {
		return err
	}
	if next != "" {
		if current == old {
			if _, _, err := resolveBinding(nil); err != nil {
				return err
			}
		}
		if err := addProfile(next, login); err != nil {
			return err
		}
	}
	if current == old {
		if next == "" {
			err = unbind()
		} else {
			err = bind(next)
		}
		if err != nil {
			if next != "" {
				err = errors.Join(err, os.Remove(filepath.Join(dir, next)))
			}
			return err
		}
	}
	if err := os.Remove(filepath.Join(dir, old)); err != nil {
		return fmt.Errorf("could not remove original profile %q: %w", old, err)
	}
	if next == "" {
		fmt.Println("Removed profile", old)
	} else {
		fmt.Printf("Renamed %s → %s\n", old, next)
	}
	return nil
}
