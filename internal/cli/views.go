package cli

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"ghplus/internal/gh"
	"ghplus/internal/pr"
)

var errTimeoutFlag = errors.New("--timeout needs a positive number of seconds and --wait")

func shortcut(c command) (command, error) {
	a := c.args
	if len(a) >= 2 && gh.ValidID(a[1]) && (a[0] == "ci" || a[0] == "pr") {
		flags := a[2:]
		for len(flags) > 0 {
			flag := flags[0]
			flags = flags[1:]
			switch {
			case flag == "--json":
			case a[0] == "pr" && flag == "--review":
				c.action = reviewPR
			case a[0] == "ci" && flag == "--wait":
				c.wait = true
			case a[0] == "ci" && flag == "--timeout":
				if len(flags) == 0 {
					return c, errTimeoutFlag
				}
				// 31 bits keeps the duration in range.
				seconds, err := strconv.ParseUint(flags[0], 10, 31)
				if err != nil || seconds == 0 {
					return c, errTimeoutFlag
				}
				c.timeout = time.Duration(seconds) * time.Second
				flags = flags[1:]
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
				return c, errors.New("usage: ghplus pr NUMBER --review or ghplus ci RUN_ID [--wait [--timeout SECONDS]] [--json] [--failed-only | --summary]")
			}
		}
		if c.action == reviewPR {
			c.json = true
			if c.compact {
				return c, errors.New("choose --review or --compact")
			}
			return c, nil
		}
		if c.timeout > 0 && !c.wait {
			return c, errTimeoutFlag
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
	hasID := len(a) == 2 && gh.ValidID(a[1])
	switch {
	case a[0] == "pr" && hasID:
		c.args = pr.ViewArgs(a[1], c.compact, json)
	case slices.Equal(a, []string{"ci", "--head"}):
		c.action, c.json = headRuns, true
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
