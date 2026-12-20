package cli

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"ghplus/internal/auth"
	"ghplus/internal/ci"
	"ghplus/internal/git"
	"ghplus/internal/pr"
)

// Only expose owner/repo, never credentials embedded in an origin URL.
var githubOrigin = regexp.MustCompile(`(?i)^(?:https?://(?:[^/]*@)?github\.com/|(?:ssh://)?git@github\.com[:/])([a-z0-9_.-]+/[a-z0-9_.-]+?)(?:\.git)?/?$`)

func contextQuery(c command) (any, error) {
	var branch string
	root, _, err := git.RepoPaths(&branch)
	if err != nil {
		return nil, err
	}
	if root == "" {
		return nil, errRepo
	}
	login, _, err := c.resolve()
	if err != nil {
		return nil, err
	}
	origin, _ := git.Command("remote", "get-url", "origin").Output()
	m := githubOrigin.FindStringSubmatch(strings.TrimSpace(string(origin)))
	result := object{"profile": c.name, "login": login, "repository": nil, "branch": branch, "authenticated": nil, "pullRequest": nil, "ci": nil}
	if len(m) > 0 {
		result["repository"] = m[1]
	}
	if c.action == statusView {
		result["gitAuthor"], result["gitAuthorStatus"] = nil, nil
	}
	if c.local {
		return result, nil
	}
	if len(m) == 0 {
		return nil, errors.New("context needs a GitHub.com origin")
	}
	if branch == "" {
		return nil, errors.New("context needs a checked-out branch")
	}
	user, token, err := auth.Verify(login)
	if err != nil {
		return nil, err
	}
	// Fetch independent views after verifying the selected login.
	var pull map[string]json.RawMessage
	var prErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		pull, prErr = pr.ForBranch(token, m[1], branch)
	}()
	run, ciErr := ci.Latest(token, m[1], branch)
	<-done
	if err := errors.Join(prErr, ciErr); err != nil {
		return nil, err
	}
	if c.action == statusView {
		result["gitAuthor"], result["gitAuthorStatus"] = auth.AuthorCheck(user, token)
	}
	result["authenticated"], result["pullRequest"], result["ci"] = true, pull, run
	return result, nil
}
