package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Change renames a profile or removes it when next is empty.
func Change(old, next string) error {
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
			if _, _, err := ResolveBinding(nil); err != nil {
				return err
			}
		}
		if err := Add(next, login); err != nil {
			return err
		}
	}
	if current == old {
		if next == "" {
			err = Unbind()
		} else {
			err = Bind(next)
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
	return nil
}
