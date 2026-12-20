package ci

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/git"
)

func Latest(token, repo, branch string) (map[string]json.RawMessage, error) {
	run, err := gh.First(token, repo, "run", "list", "--branch", branch, "--json", "databaseId,workflowName,status,conclusion,url")
	if run != nil && string(run["conclusion"]) == `"failure"` {
		id := string(run["databaseId"])
		if !gh.ValidID(id) {
			return nil, gh.ErrData
		}
		count, err := gh.Fetch(token, "run", "view", id, "--repo", repo, "--json", "jobs", "--jq", `[.jobs[] | select(.conclusion == "failure")] | length`)
		if err != nil {
			return nil, err
		}
		run["failedJobs"] = count
	}
	return run, err
}

func BranchArgs(branch string, json bool) ([]string, error) {
	if branch == "" {
		out, err := git.Command("branch", "--show-current").Output()
		branch = strings.TrimSpace(string(out))
		if err != nil || branch == "" {
			return nil, errors.New("ci needs a checked-out branch; try ghplus run list")
		}
	}
	if json {
		// The runs endpoint includes the workflow name, so no workflow lookup is needed.
		endpoint := "repos/{owner}/{repo}/actions/runs?per_page=20&exclude_pull_requests=true&branch=" + url.QueryEscape(branch)
		return []string{"api", endpoint, "--jq", `.workflow_runs | map({databaseId:.id,workflowName:(.name // ""),displayTitle:(.display_title // ""),status,conclusion:(.conclusion // ""),url:.html_url})`}, nil
	}
	return []string{"run", "list", "--branch", branch}, nil
}
