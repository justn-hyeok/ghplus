package main

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
)

func view(args []string) ([]string, error) {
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
	var id uint64
	if len(a) == 2 {
		id, _ = strconv.ParseUint(a[1], 10, 64)
	}
	switch {
	case a[0] == "pr" && id > 0:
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
		out, err := exec.Command("git", "branch", "--show-current").Output()
		branch := strings.TrimSpace(string(out))
		if err != nil || branch == "" {
			return nil, errors.New("ci needs a checked-out branch; try plusgh run list")
		}
		return fields([]string{"run", "list", "--branch", branch}, "databaseId,workflowName,displayTitle,status,conclusion,url"), nil
	case a[0] == "ci" && id > 0:
		cmd := []string{"run", "view", a[1]}
		if json {
			return fields(cmd, "databaseId,workflowName,status,conclusion,url,jobs"), nil
		}
		return append(cmd, "--log-failed"), nil
	case a[0] == "ci":
		return nil, errors.New("usage: plusgh ci [RUN_ID] [--json]")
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
