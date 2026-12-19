package main

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

func validID(s string) bool {
	id, err := strconv.ParseUint(s, 10, 64)
	return err == nil && id > 0
}

func detailID(args []string) string {
	if len(args) == 3 && args[0] == "ci" && args[2] == "--json" && validID(args[1]) {
		return args[1]
	}
	return ""
}

func view(args []string, branch string) ([]string, error) {
	a := args
	json := len(a) > 0 && a[len(a)-1] == "--json"
	if json {
		a = a[:len(a)-1]
	}
	fields := func(command []string, names string) []string {
		if json {
			return append(command, "--json", names)
		}
		return command
	}
	if len(a) == 0 {
		return fields([]string{"pr", "status"}, "number,title,url,reviewDecision,statusCheckRollup"), nil
	}
	hasID := len(a) == 2 && validID(a[1])
	switch {
	case a[0] == "pr" && hasID:
		cmd := []string{"pr", "view", a[1], "--json", "number,title,url,state,additions,deletions,changedFiles,mergeable,mergeStateStatus,reviewDecision,latestReviews,statusCheckRollup"}
		if !json {
			cmd = append(cmd, "--jq", `"#\(.number) \(.title) [\(.state)]", .url,
"\(.changedFiles) files  +\(.additions) -\(.deletions)",
(if .state == "OPEN" then "Merge: \(.mergeable) / \(.mergeStateStatus)" else empty end),
(if .reviewDecision != "" and .reviewDecision != null then "Review: \(.reviewDecision)" else empty end),
(.latestReviews[]? | "  \(.author.login): \(.state)"),
(.statusCheckRollup[]? | "  \(.name // .context): \(if (.conclusion // "") == "" then (.status // .state) else .conclusion end)")`)
		}
		return cmd, nil
	case a[0] == "ci" && len(a) == 1:
		if branch == "" {
			out, err := gitCommand("branch", "--show-current").Output()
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
	case a[0] == "ci" && hasID && !json:
		return []string{"run", "view", a[1], "--log-failed"}, nil
	case a[0] == "ci":
		return nil, errors.New("usage: ghplus ci [RUN_ID] [--json]")
	case a[0] == "mine" && len(a) == 1:
		return fields([]string{"search", "prs", "--author=@me", "--state=open"}, "repository,number,title,url,updatedAt"), nil
	case a[0] == "inbox" && len(a) == 1:
		cmd := []string{"api", "notifications"}
		if !json {
			cmd = append(cmd, "--jq", `.[] | [.repository.full_name,.reason,.subject.title] | @tsv`)
		}
		return cmd, nil
	}
	return args, nil
}
