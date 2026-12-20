package pr

import (
	"encoding/json"

	"ghplus/internal/gh"
)

func ForBranch(token, repo, branch string) (map[string]json.RawMessage, error) {
	return gh.First(token, repo, "pr", "list", "--head", branch, "--state", "open", "--json", "number,title,state,url,reviewDecision,mergeable,mergeStateStatus")
}

func ViewArgs(id string, compact, json bool) []string {
	cmd := []string{"pr", "view", id, "--json", "number,title,url,state,additions,deletions,changedFiles,mergeable,mergeStateStatus,reviewDecision,latestReviews,statusCheckRollup"}
	if compact {
		cmd[4] = "number,title,url,state,reviewDecision,mergeable,mergeStateStatus"
	}
	if !json {
		cmd = append(cmd, "--jq", `"#\(.number) \(.title) [\(.state)]", .url,
"\(.changedFiles) files  +\(.additions) -\(.deletions)",
(if .state == "OPEN" then "Merge: \(.mergeable) / \(.mergeStateStatus)" else empty end),
(if .reviewDecision != "" and .reviewDecision != null then "Review: \(.reviewDecision)" else empty end),
(.latestReviews[]? | "  \(.author.login): \(.state)"),
(.statusCheckRollup[]? | "  \(.name // .context): \(if (.conclusion // "") == "" then (.status // .state) else .conclusion end)")`)
	}
	return cmd
}
