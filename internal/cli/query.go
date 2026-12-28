package cli

import (
	"errors"
	"strings"

	"ghplus/internal/agent"
	"ghplus/internal/auth"
	"ghplus/internal/ci"
	"ghplus/internal/gh"
	"ghplus/internal/pr"
	"ghplus/internal/profile"
)

type object = map[string]any

var errRepo = errors.New("not in a Git repository")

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
	case errors.Is(err, auth.ErrMismatch), errors.Is(err, profile.ErrMismatch):
		code = "LOGIN_MISMATCH"
	case errors.Is(err, gh.ErrAuth):
		code = "AUTH_REQUIRED"
	case errors.Is(err, profile.ErrNoPin):
		code = "PROFILE_NOT_PINNED"
	case errors.Is(err, profile.ErrAmbiguous):
		code = "PROFILE_AMBIGUOUS"
	case errors.Is(err, errRepo), errors.Is(err, profile.ErrNoRepo):
		code = "NOT_IN_REPOSITORY"
	case errors.Is(err, gh.ErrRate):
		code = "RATE_LIMITED"
	case errors.Is(err, gh.ErrQuery), errors.Is(err, auth.ErrVerify):
		code = "GITHUB_ERROR"
	case errors.Is(err, gh.ErrData):
		code = "INVALID_RESPONSE"
	case errors.Is(err, ci.ErrTimeout):
		code = "WAIT_TIMEOUT"
	}
	return object{"code": code, "message": err.Error(), "retryable": code == "RATE_LIMITED" || code == "WAIT_TIMEOUT"}
}

func profilesJSON(verify bool) (any, error) {
	checks, err := checkProfiles(verify)
	if err != nil {
		return nil, err
	}
	rows := make([]object, 0, len(checks))
	failed := false
	for _, check := range checks {
		row := object{"profile": check.name, "login": check.login}
		if verify {
			row["authenticated"] = check.err == nil
		}
		if check.err != nil {
			failed = true
			row["error"] = errorDetail(check.err)
		}
		rows = append(rows, row)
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
		user, token, err := auth.Verify(login)
		if err != nil {
			return nil, err
		}
		message, status := auth.AuthorCheck(user, token)
		return object{"profile": c.name, "login": login, "authenticated": true, "gitAuthor": message, "gitAuthorStatus": status}, nil
	case branchRuns:
		c.args, err = ci.BranchArgs(branch, true)
		if err != nil {
			return nil, err
		}
	}
	token, err := auth.Token(login, c.expected != "")
	if err != nil {
		return nil, err
	}
	if c.action == headRuns {
		return ci.Head(token)
	}
	if c.action == reviewPR || c.action == readyPR {
		return pr.Review(token, c.args[1], c.action == reviewPR)
	}
	if c.action != runJobs {
		return gh.Fetch(token, c.args...)
	}
	return ci.Run(token, c.args[1], ci.Options{Wait: c.wait, FailedOnly: c.failedOnly, Summary: c.summary, Timeout: c.timeout})
}
