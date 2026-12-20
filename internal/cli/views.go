package cli

import (
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"ghplus/internal/git"
)

func validID(s string) bool {
	id, err := strconv.ParseUint(s, 10, 64)
	return err == nil && id > 0
}

func shortcut(c command) (command, error) {
	a := c.args
	if len(a) >= 2 && validID(a[1]) && (a[0] == "ci" || a[0] == "pr") {
		for _, flag := range a[2:] {
			switch {
			case flag == "--json":
			case a[0] == "pr" && flag == "--review":
				c.action = reviewPR
			case a[0] == "ci" && flag == "--wait":
				c.wait = true
			case a[0] == "pr" && flag == "--compact":
				c.compact = true
			case a[0] == "ci" && flag == "--failed-only":
				c.failedOnly = true
			case a[0] == "ci" && flag == "--summary":
				c.summary = true
			default:
				if a[0] == "pr" && !slices.Contains(a[2:], "--review") {
					return c, nil
				}
				return c, errors.New("usage: ghplus pr NUMBER --review or ghplus ci RUN_ID [--wait] [--json] [--failed-only | --summary]")
			}
		}
		if c.action == reviewPR {
			c.json = true
			if c.compact {
				return c, errors.New("choose --review or --compact")
			}
			return c, nil
		}
		if c.compact || c.summary || c.failedOnly || c.wait {
			if c.failedOnly && c.summary {
				return c, errors.New("choose --summary or --failed-only")
			}
			a = []string{a[0], a[1], "--json"}
			c.args = a
		}
	}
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
	c.json = json
	if len(a) == 0 {
		c.args = fields([]string{"pr", "status"}, "number,title,url,reviewDecision,statusCheckRollup")
		return c, nil
	}
	hasID := len(a) == 2 && validID(a[1])
	switch {
	case a[0] == "pr" && hasID:
		cmd := []string{"pr", "view", a[1], "--json", "number,title,url,state,additions,deletions,changedFiles,mergeable,mergeStateStatus,reviewDecision,latestReviews,statusCheckRollup"}
		if c.compact {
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
		c.args = cmd
	case a[0] == "ci" && len(a) == 1:
		c.action = branchRuns
		c.json = json
	case a[0] == "ci" && hasID && json:
		c.action = runJobs
	case a[0] == "ci" && hasID:
		c.args = []string{"run", "view", a[1], "--log-failed"}
	case a[0] == "ci":
		return c, errors.New("usage: ghplus ci [RUN_ID] [--json]")
	case a[0] == "mine" && len(a) == 1:
		c.args = fields([]string{"search", "prs", "--author=@me", "--state=open"}, "repository,number,title,url,updatedAt")
	case a[0] == "inbox" && len(a) == 1:
		cmd := []string{"api", "notifications"}
		if !json {
			cmd = append(cmd, "--jq", `.[] | [.repository.full_name,.reason,.subject.title] | @tsv`)
		}
		c.args = cmd
	default:
		c.json = false
	}
	return c, nil
}

func branchView(branch string, json bool) ([]string, error) {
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
