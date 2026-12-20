package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"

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

type profileCheck struct {
	name, login string
	err         error
}

func checkProfiles(verify bool) ([]profileCheck, error) {
	var rows []profileCheck
	err := profile.Each(func(name, login string, err error) error {
		rows = append(rows, profileCheck{name, login, err})
		return nil
	})
	if err != nil || !verify {
		return rows, err
	}
	if len(rows) == 0 {
		return nil, errors.New("no profiles registered")
	}

	// Limit concurrent keychain and API calls. Keep the directory's sorted order.
	var wg sync.WaitGroup
	pending := make(chan *profileCheck)
	for range min(4, len(rows)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for row := range pending {
				_, _, row.err = auth.Verify(row.login)
			}
		}()
	}
	for i := range rows {
		if rows[i].err == nil {
			pending <- &rows[i]
		}
	}
	close(pending)
	wg.Wait()
	return rows, nil
}

func doctorAll() error {
	rows, err := checkProfiles(true)
	if err != nil {
		return err
	}
	failed := 0
	for _, row := range rows {
		if row.err != nil {
			failed++
			fmt.Printf("%q: %v\n", row.name, row.err)
		} else {
			fmt.Printf("%s → github.com/%s · authenticated\n", row.name, row.login)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d profiles failed", failed, len(rows))
	}
	return nil
}
