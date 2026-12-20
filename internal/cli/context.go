package cli

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"ghplus/internal/auth"
	"ghplus/internal/gh"
	"ghplus/internal/git"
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
	first := func(args ...string) (map[string]json.RawMessage, error) {
		raw, err := gh.Fetch(token, append(args, "--repo", m[1], "--limit", "1")...)
		if err != nil {
			return nil, err
		}
		var rows []map[string]json.RawMessage
		if json.Unmarshal(raw, &rows) != nil {
			return nil, gh.ErrData
		}
		if len(rows) == 0 {
			return nil, nil
		}
		return rows[0], nil
	}
	// Fetch independent views after verifying the selected login.
	var pr map[string]json.RawMessage
	var prErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		pr, prErr = first("pr", "list", "--head", branch, "--state", "open", "--json", "number,title,state,url,reviewDecision,mergeable,mergeStateStatus")
	}()
	ci, ciErr := first("run", "list", "--branch", branch, "--json", "databaseId,workflowName,status,conclusion,url")
	<-done
	if err := errors.Join(prErr, ciErr); err != nil {
		return nil, err
	}
	if ci != nil && string(ci["conclusion"]) == `"failure"` {
		id := string(ci["databaseId"])
		if !validID(id) {
			return nil, gh.ErrData
		}
		count, err := gh.Fetch(token, "run", "view", id, "--repo", m[1], "--json", "jobs", "--jq", `[.jobs[] | select(.conclusion == "failure")] | length`)
		if err != nil {
			return nil, err
		}
		ci["failedJobs"] = count
	}
	if c.action == statusView {
		result["gitAuthor"], result["gitAuthorStatus"] = auth.AuthorCheck(user, token)
	}
	result["authenticated"], result["pullRequest"], result["ci"] = true, pr, ci
	return result, nil
}
