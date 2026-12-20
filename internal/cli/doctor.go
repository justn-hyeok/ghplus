package cli

import (
	"errors"
	"fmt"
	"os/exec"

	"ghplus/internal/auth"
	"ghplus/internal/profile"
)

func doctor(name, login string) error {
	user, token, err := auth.Verify(login)
	if err != nil {
		return err
	}
	fmt.Printf("%s → github.com/%s\n", name, login)
	path, _ := exec.LookPath("gh")
	fmt.Println("gh:", path, "· authenticated · API reachable")
	message, _ := auth.AuthorCheck(user, token)
	fmt.Println("Git author:", message)
	fmt.Println("Git push and SSH use separate credentials. Their identity was not checked.")
	return nil
}

func doctorAll() error {
	total, failed := 0, 0
	err := profile.Each(func(name, login string, err error) error {
		total++
		if err == nil {
			_, _, err = auth.Verify(login)
		}
		if err != nil {
			failed++
			fmt.Printf("%q: %v\n", name, err)
		} else {
			fmt.Printf("%s → github.com/%s · authenticated\n", name, login)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if total == 0 {
		return errors.New("no profiles registered")
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d profiles failed", failed, total)
	}
	return nil
}
