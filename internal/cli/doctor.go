package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/git"
	"ghplus/internal/profile"
)

func verifiedAccount(login string) (githubUser, string, error) {
	token, err := account(login)
	if err != nil {
		return githubUser{}, "", err
	}
	actual, err := identity(token)
	if err != nil {
		return githubUser{}, "", err
	}
	if !strings.EqualFold(actual.Login, login) {
		return githubUser{}, "", errMismatch
	}
	return actual, token, nil
}

func doctor(name, login string) error {
	user, token, err := verifiedAccount(login)
	if err != nil {
		return err
	}
	fmt.Printf("%s → github.com/%s\n", name, login)
	path, _ := exec.LookPath("gh")
	fmt.Println("gh:", path, "· authenticated · API reachable")
	message, _ := authorCheck(user, token)
	fmt.Println("Git author:", message)
	fmt.Println("Git push and SSH use separate credentials. Their identity was not checked.")
	return nil
}

func authorCheck(user githubUser, token string) (message, status string) {
	ident, err := git.Command("var", "GIT_AUTHOR_IDENT").Output()
	_, rest, ok := strings.Cut(string(ident), "<")
	email, _, closed := strings.Cut(rest, ">")
	if err != nil || !ok || !closed || email == "" {
		return "unknown (Git author unavailable)", "unknown"
	}
	const domain = "@users.noreply.github.com"
	const match = "matches the selected GitHub account"
	const unknown = "unknown (GitHub email verification unavailable)"
	if strings.EqualFold(email, user.Login+domain) {
		return match, "match"
	}
	if strings.HasSuffix(strings.ToLower(email), domain) {
		if user.ID <= 0 {
			return unknown, "unknown"
		}
		if strings.EqualFold(email, fmt.Sprintf("%d+%s%s", user.ID, user.Login, domain)) {
			return match, "match"
		}
		return "warning: differs from the selected GitHub noreply address", "mismatch"
	}
	if strings.EqualFold(email, user.Email) {
		return "matches the selected GitHub profile email", "match"
	}
	cmd := gh.Command("api", "user/emails", "--hostname", "github.com", "--paginate", "--jq", ".[] | select(.verified == true) | .email")
	cmd.Env = append(cmd.Env, "GH_TOKEN="+token)
	data, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return unknown, "unknown"
	}
	for _, verified := range strings.Fields(string(data)) {
		if strings.EqualFold(email, verified) {
			return match, "match"
		}
	}
	return "warning: not among the selected account's verified GitHub emails", "mismatch"
}

func doctorAll() error {
	total, failed := 0, 0
	err := profile.Each(func(name, login string, err error) error {
		total++
		if err == nil {
			_, _, err = verifiedAccount(login)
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
