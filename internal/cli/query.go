package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"

	"ghplus/internal/agent"
	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

type object = map[string]any

var errRate = errors.New("GitHub rate limit reached; wait for reset")
var errRepo = errors.New("not in a Git repository")
var errQuery = errors.New("GitHub query failed")
var errData = errors.New("invalid GitHub response")

func ghFailure(err, fallback error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		text := strings.ToLower(string(exit.Stderr))
		switch {
		case strings.Contains(text, "rate limit"), strings.Contains(text, "http 429"):
			return errRate
		case strings.Contains(text, "http 401"):
			return errAuth
		}
	}
	return fallback
}

func problem(err error) any {
	var many *profileErrors
	if errors.As(err, &many) {
		return object{"error": object{"code": "PROFILE_CHECK_FAILED", "message": err.Error(), "retryable": false}, "profiles": many.rows}
	}
	return object{"error": errorDetail(err)}
}

func errorDetail(err error) object {
	code := "INVALID_ARGUMENT"
	switch {
	case errors.Is(err, errUnbound):
		code = "PROFILE_NOT_BOUND"
	case errors.Is(err, profile.ErrNotFound):
		code = "PROFILE_NOT_FOUND"
	case errors.Is(err, errMismatch), errors.Is(err, profile.ErrMismatch):
		code = "LOGIN_MISMATCH"
	case errors.Is(err, errAuth):
		code = "AUTH_REQUIRED"
	case errors.Is(err, profile.ErrNoPin):
		code = "PROFILE_NOT_PINNED"
	case errors.Is(err, profile.ErrAmbiguous):
		code = "PROFILE_AMBIGUOUS"
	case errors.Is(err, errRepo), errors.Is(err, profile.ErrNoRepo):
		code = "NOT_IN_REPOSITORY"
	case errors.Is(err, errRate):
		code = "RATE_LIMITED"
	case errors.Is(err, errQuery), errors.Is(err, errVerify):
		code = "GITHUB_ERROR"
	case errors.Is(err, errData):
		code = "INVALID_RESPONSE"
	}
	return object{"code": code, "message": err.Error(), "retryable": code == "RATE_LIMITED"}
}

func fetch(token string, args ...string) (json.RawMessage, error) {
	cmd := gh.Command(args...)
	cmd.Env = append(cmd.Env, "GH_TOKEN="+token, "GH_PROMPT_DISABLED=1")
	b, err := cmd.Output()
	if err != nil {
		return nil, ghFailure(err, errQuery)
	}
	if !json.Valid(b) {
		return nil, errData
	}
	return b, nil
}

func profilesJSON(verify bool) (any, error) {
	rows := []object{}
	failed := false
	err := profile.Each(func(name, login string, err error) error {
		row := object{"profile": name, "login": login}
		if verify && err == nil {
			_, _, err = verifiedAccount(login)
		}
		if verify {
			row["authenticated"] = err == nil
		}
		if err != nil {
			failed = true
			row["error"] = errorDetail(err)
		}
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if verify && len(rows) == 0 {
		return nil, errors.New("no profiles registered")
	}
	if failed {
		return nil, &profileErrors{rows}
	}
	return rows, nil
}

type profileErrors struct{ rows []object }

func (e *profileErrors) Error() string { return "one or more profiles failed" }

func query(c command) (any, error) {
	switch c.action {
	case describe:
		return agent.Schema(strings.Join(c.args, " "))
	case listProfiles, diagnoseAll:
		return profilesJSON(c.action == diagnoseAll)
	case inspect, statusView:
		return contextQuery(c)
	}
	login, branch, err := c.resolve()
	if err != nil {
		return nil, err
	}
	switch c.action {
	case who:
		return object{"profile": c.name, "login": login}, nil
	case diagnose:
		user, token, err := verifiedAccount(login)
		if err != nil {
			return nil, err
		}
		message, status := authorCheck(user, token)
		return object{"profile": c.name, "login": login, "authenticated": true, "gitAuthor": message, "gitAuthorStatus": status}, nil
	case branchRuns:
		c.args, err = branchView(branch, true)
		if err != nil {
			return nil, err
		}
	}
	token, err := c.commandToken(login)
	if err != nil {
		return nil, err
	}
	if c.action == reviewPR || c.action == readyPR {
		return pullRequest(token, c.args[1], c.action == reviewPR)
	}
	if c.action != runJobs {
		return fetch(token, c.args...)
	}
	if c.wait {
		cmd := gh.Command("run", "watch", c.args[1], "--interval", "10", "--compact")
		cmd.Env = append(cmd.Env, "GH_TOKEN="+token, "GH_PROMPT_DISABLED=1")
		if err := cmd.Run(); err != nil {
			return nil, ghFailure(err, errQuery)
		}
	}
	var out bytes.Buffer
	if err := gh.WriteRunDetail(&out, c.args[1], token); err != nil {
		return nil, ghFailure(err, errQuery)
	}
	if c.wait {
		var run struct{ Status, Conclusion string }
		if json.Unmarshal(out.Bytes(), &run) != nil || run.Status != "completed" || run.Conclusion == "" {
			return nil, errData
		}
	}
	if c.failedOnly || c.summary {
		return filterRun(out.Bytes(), c.summary, token, c.args[1])
	}
	return json.RawMessage(out.Bytes()), nil
}
