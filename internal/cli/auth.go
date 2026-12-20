package cli

import (
	"encoding/json"
	"errors"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

var errAuth = errors.New("no saved github.com login available for this account; check gh auth status")
var errMismatch = errors.New("GitHub login mismatch")
var errVerify = errors.New("cannot verify GitHub login; check authentication and network")

func account(login string) (string, error) {
	b, err := gh.Command("auth", "token", "--hostname", "github.com", "--user", login).Output()
	token := strings.TrimSpace(string(b))
	if err != nil || token == "" {
		return "", errAuth
	}
	return token, nil
}

func (c command) commandToken(login string) (string, error) {
	if c.expected != "" {
		_, token, err := verifiedAccount(login)
		return token, err
	}
	return account(login)
}

type githubUser struct {
	Login string
	ID    int64
	Email string
}

func identity(token string) (githubUser, error) {
	var user githubUser
	c := gh.Command("api", "user", "--hostname", "github.com", "--jq", "{login,id,email}")
	if token != "" {
		c.Env = append(c.Env, "GH_TOKEN="+token)
	}
	b, err := c.Output()
	if err != nil || json.Unmarshal(b, &user) != nil || !profile.ValidLogin(user.Login) {
		return githubUser{}, ghFailure(err, errVerify)
	}
	return user, nil
}
