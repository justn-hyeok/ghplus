package pr

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestReviewSnapshot(t *testing.T) {
	cleanReview, err := os.ReadFile("testdata/review.json")
	if err != nil {
		t.Fatal(err)
	}
	var p reviewSnapshot
	if err := json.Unmarshal(cleanReview, &p); err != nil {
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
