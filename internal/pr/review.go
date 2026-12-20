package pr

import (
	"encoding/json"
	"strconv"
	"strings"

	"ghplus/internal/gh"
)

// Keep checks, reviews and files on the same PR snapshot.
const reviewQuery = `query($owner:String!, $name:String!, $number:Int!, $details:Boolean!) {
 repository(owner:$owner,name:$name) {
  pullRequest(number:$number) {
   number title url headRefOid state isDraft mergeable mergeStateStatus reviewDecision
   files(first:100) @include(if:$details) { totalCount nodes { path additions deletions changeType } }
   latestOpinionatedReviews(first:100) { totalCount nodes { state } }
   reviewThreads(first:100) { totalCount nodes {
    isResolved path @include(if:$details) line @include(if:$details)
    comments(last:1) @include(if:$details) { nodes { url } }
   } }
   commits(last:1) { nodes { commit { oid statusCheckRollup { state } } } }
  }
 }
}`

type connection[T any] struct {
	TotalCount int
	Nodes      []T
}

type reviewThread struct {
	IsResolved bool            `json:"isResolved"`
	Path       string          `json:"path"`
	Line       *int            `json:"line"`
	Comments   json.RawMessage `json:"comments"`
}

type reviewSnapshot struct {
	Number                           int
	Title, URL, HeadRefOid           string
	State, Mergeable                 string
	MergeStateStatus, ReviewDecision string
	IsDraft                          bool
	Files                            connection[json.RawMessage]
	LatestOpinionatedReviews         connection[struct{ State string }]
	ReviewThreads                    connection[reviewThread]
	Commits                          struct {
		Nodes []struct {
			Commit struct {
				Oid               string
				StatusCheckRollup struct{ State string }
			}
		}
	}
}

func Review(token, id string, details bool) (any, error) {
	raw, err := gh.Fetch(token, "api", "graphql", "-f", "query="+reviewQuery,
		"-F", "owner={owner}", "-F", "name={repo}", "-F", "number="+id,
		"-F", "details="+strconv.FormatBool(details), "--jq", ".data.repository.pullRequest")
	if err != nil {
		return nil, err
	}
	var p reviewSnapshot
	if json.Unmarshal(raw, &p) != nil || p.Number <= 0 || strconv.Itoa(p.Number) != strings.TrimLeft(id, "0") || p.HeadRefOid == "" {
		return nil, gh.ErrData
	}
	return p.result(details), nil
}

func (p *reviewSnapshot) result(details bool) map[string]any {
	blockers := []string{}
	unknown := []string{}
	if p.State != "OPEN" {
		blockers = append(blockers, "NOT_OPEN")
	}
	if p.IsDraft || p.MergeStateStatus == "DRAFT" {
		blockers = append(blockers, "DRAFT")
	}
	if p.Mergeable == "CONFLICTING" || p.MergeStateStatus == "DIRTY" {
		blockers = append(blockers, "CONFLICTS")
	} else if p.Mergeable != "MERGEABLE" {
		unknown = append(unknown, "MERGEABILITY")
	}
	switch p.MergeStateStatus {
	case "CLEAN", "DIRTY", "DRAFT":
	case "BLOCKED", "BEHIND", "UNSTABLE", "HAS_HOOKS":
		blockers = append(blockers, p.MergeStateStatus)
	default:
		unknown = append(unknown, "MERGE_STATE")
	}
	switch p.ReviewDecision {
	case "APPROVED":
	case "CHANGES_REQUESTED", "REVIEW_REQUIRED":
		blockers = append(blockers, p.ReviewDecision)
	default:
		unknown = append(unknown, "REVIEW_DECISION")
	}
	ci := "unknown"
	if len(p.Commits.Nodes) == 1 && p.Commits.Nodes[0].Commit.Oid == p.HeadRefOid {
		ci = strings.ToLower(p.Commits.Nodes[0].Commit.StatusCheckRollup.State)
	}
	switch ci {
	case "success":
	case "pending", "expected", "failure", "error":
		blockers = append(blockers, "CI_"+strings.ToUpper(ci))
	default:
		ci = "unknown"
		unknown = append(unknown, "CHECKS")
	}
	approvals := 0
	for _, r := range p.LatestOpinionatedReviews.Nodes {
		if r.State == "APPROVED" {
			approvals++
		}
	}
	if (p.ReviewDecision == "APPROVED" && approvals == 0) || p.LatestOpinionatedReviews.Nodes == nil || len(p.LatestOpinionatedReviews.Nodes) != p.LatestOpinionatedReviews.TotalCount {
		unknown = append(unknown, "REVIEWS")
	}
	threads := []reviewThread{}
	for _, t := range p.ReviewThreads.Nodes {
		if !t.IsResolved {
			threads = append(threads, t)
		}
	}
	if p.ReviewThreads.Nodes == nil || len(p.ReviewThreads.Nodes) != p.ReviewThreads.TotalCount {
		unknown = append(unknown, "THREADS")
	}
	if len(threads) > 0 {
		blockers = append(blockers, "UNRESOLVED_REVIEW")
	}
	result := map[string]any{
		"number": p.Number, "headRefOid": p.HeadRefOid, "ci": ci,
		"mergeStateStatus": p.MergeStateStatus, "reviewDecision": p.ReviewDecision,
		"approvals": approvals, "unresolvedThreads": len(threads),
		"blockers": blockers, "unknown": unknown, "conflicts": nil,
	}
	if p.Mergeable == "CONFLICTING" || p.MergeStateStatus == "DIRTY" {
		result["conflicts"] = true
	} else if p.Mergeable == "MERGEABLE" {
		result["conflicts"] = false
	}
	switch {
	case len(blockers) > 0:
		result["ready"], result["status"] = false, "blocked"
	case len(unknown) > 0:
		result["ready"], result["status"] = nil, "unknown"
	default:
		result["ready"], result["status"] = true, "ready"
	}
	if details {
		result["title"], result["url"], result["state"] = p.Title, p.URL, p.State
		result["files"], result["changedFiles"], result["filesTruncated"] = p.Files.Nodes, p.Files.TotalCount, len(p.Files.Nodes) != p.Files.TotalCount
		result["threads"] = threads
	}
	return result
}
