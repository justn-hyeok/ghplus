package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

type importResult struct {
	Login   string `json:"login"`
	Profile string `json:"profile,omitempty"`
	Status  string `json:"status"`
}

func importProfiles(preview, asJSON bool) error {
	aliases := map[string]string{}
	taken := map[string]bool{}
	if err := profile.Each(func(name, login string, err error) error {
		aliases[strings.ToLower(login)] = name
		taken[strings.ToLower(name)] = true
		return err
	}); err != nil {
		return err
	}

	data, err := gh.Command("auth", "status", "--hostname", "github.com", "--json", "hosts", "--jq", `[.hosts["github.com"][] | {login,state}]`).Output()
	var accounts []struct{ Login, State string }
	if err != nil || json.Unmarshal(data, &accounts) != nil || len(accounts) == 0 {
		return ghFailure(err, errors.New("cannot list saved accounts; check gh auth status --hostname github.com --json hosts"))
	}
	rows := make([]importResult, 0, len(accounts))
	for _, a := range accounts {
		login := a.Login
		key := strings.ToLower(login)
		row := importResult{Login: login}
		switch {
		case !profile.ValidLogin(login):
			row.Login = ""
			row.Status = "unavailable"
		case a.State != "success":
			row.Status = "unavailable"
		case aliases[key] != "":
			row.Profile = aliases[key]
			row.Status = "existing"
		case taken[key]:
			row.Status = "conflict"
		case !profile.ValidName(login):
			row.Status = "needs-alias"
		default:
			row.Profile = login
			row.Status = "would-import"
			if !preview {
				if err := profile.Add(login, login); err != nil {
					return err
				}
				row.Status = "imported"
			}
			aliases[key] = login
		}
		rows = append(rows, row)
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	for _, row := range rows {
		fmt.Printf("%s\t%s\t%s\n", row.Status, row.Login, row.Profile)
	}
	return nil
}
