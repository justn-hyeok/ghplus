package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ghplus/internal/profile"
)

const cleanReview = `{
 "number":42,"headRefOid":"abc","state":"OPEN","isDraft":false,
 "mergeable":"MERGEABLE","mergeStateStatus":"CLEAN","reviewDecision":"APPROVED",
 "commits":{"nodes":[{"commit":{"oid":"abc","statusCheckRollup":{"state":"SUCCESS"}}}]},
 "latestOpinionatedReviews":{"totalCount":1,"nodes":[{"state":"APPROVED"}]},
 "reviewThreads":{"totalCount":1,"nodes":[{"isResolved":true}]}
}`

func TestReviewSnapshot(t *testing.T) {
	var p reviewSnapshot
	if err := json.Unmarshal([]byte(cleanReview), &p); err != nil {
		t.Fatal(err)
	}
	check := func(status string, ready any, field, reason string) {
		t.Helper()
		got := p.result(false)
		if got["status"] != status || got["ready"] != ready || reason != "" && !slices.Contains(got[field].([]string), reason) {
			t.Fatal(got)
		}
	}
	check("ready", true, "", "")
	p.Commits.Nodes[0].Commit.Oid = "previous"
	check("unknown", nil, "unknown", "CHECKS")
	p.Mergeable, p.MergeStateStatus, p.ReviewDecision = "UNKNOWN", "UNKNOWN", ""
	p.LatestOpinionatedReviews.TotalCount = 101
	p.ReviewThreads.TotalCount = 101
	for _, reason := range []string{"MERGEABILITY", "MERGE_STATE", "REVIEW_DECISION", "REVIEWS", "THREADS"} {
		check("unknown", nil, "unknown", reason)
	}
	p.Commits.Nodes[0].Commit.Oid = "abc"
	p.Commits.Nodes[0].Commit.StatusCheckRollup.State = "FAILURE"
	p.State, p.IsDraft, p.Mergeable, p.MergeStateStatus, p.ReviewDecision = "CLOSED", true, "CONFLICTING", "BLOCKED", "CHANGES_REQUESTED"
	p.ReviewThreads.Nodes[0].IsResolved = false
	for _, reason := range []string{"CI_FAILURE", "NOT_OPEN", "DRAFT", "CONFLICTS", "BLOCKED", "CHANGES_REQUESTED", "UNRESOLVED_REVIEW"} {
		check("blocked", false, "blockers", reason)
	}
}

func TestReviewQuery(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	t.Setenv("SNAPSHOT", cleanReview)
	if err := profile.Add("home", "alice"); err != nil {
		t.Fatal(err)
	}
	fake := `#!/bin/sh
case "$1 $2" in
 "auth token") echo alice ;;
 "api graphql") test "$GH_TOKEN" = alice || exit 2; echo "$SNAPSHOT" ;;
 *) exit 1 ;;
esac`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"ready", "42"}, {"pr", "42", "--review"}} {
		c, err := parseCommand(append([]string{"--profile", "home"}, args...))
		if err != nil || !c.json {
			t.Fatal(c, err)
		}
		v, err := query(c)
		if err != nil {
			t.Fatal(err)
		}
		got := v.(object)
		_, details := got["files"]
		if got["ready"] != true || got["approvals"] != 1 || details != (args[0] == "pr") {
			t.Fatal(got)
		}
	}
}
