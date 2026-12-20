package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/git"
	"ghplus/internal/profile"
)

var ErrMismatch = errors.New("GitHub login mismatch")
var ErrVerify = errors.New("cannot verify GitHub login; check authentication and network")

func account(login string) (string, error) {
	b, err := gh.Command("auth", "token", "--hostname", "github.com", "--user", login).Output()
	token := strings.TrimSpace(string(b))
	if err != nil || token == "" {
		return "", gh.ErrAuth
	}
	return token, nil
}

func Token(login string, verify bool) (string, error) {
	if verify {
		_, token, err := Verify(login)
		return token, err
	}
	return account(login)
}

type User struct {
	Login string
	ID    int64
	Email string
}

func Identity(token string) (User, error) {
	var user User
	c := gh.Command("api", "user", "--hostname", "github.com", "--jq", "{login,id,email}")
	if token != "" {
		c.Env = append(c.Env, "GH_TOKEN="+token)
	}
	b, err := c.Output()
	if err != nil || json.Unmarshal(b, &user) != nil || !profile.ValidLogin(user.Login) {
		return User{}, gh.Failure(err, ErrVerify)
	}
	return user, nil
}

func Verify(login string) (User, string, error) {
	token, err := account(login)
	if err != nil {
		return User{}, "", err
	}
	actual, err := Identity(token)
	if err != nil {
		return User{}, "", err
	}
	if !strings.EqualFold(actual.Login, login) {
		return User{}, "", ErrMismatch
	}
	return actual, token, nil
}

func AuthorCheck(user User, token string) (message, status string) {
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

type SavedLogin struct{ Login, State string }

func SavedLogins() ([]SavedLogin, error) {
	data, err := gh.Command("auth", "status", "--hostname", "github.com", "--json", "hosts", "--jq", `[.hosts["github.com"][] | {login,state}]`).Output()
	var accounts []SavedLogin
	if err != nil || json.Unmarshal(data, &accounts) != nil || len(accounts) == 0 {
		return nil, gh.Failure(err, errors.New("cannot list saved accounts; check gh auth status --hostname github.com --json hosts"))
	}
	return accounts, nil
}
