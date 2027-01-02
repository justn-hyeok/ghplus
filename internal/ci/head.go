package ci

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"ghplus/internal/gh"
	"ghplus/internal/git"
)

type headRun struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	URL        string `json:"html_url"`
}

// Head reports every Actions run for this SHA, including separate events
// for the same workflow. GitHub caps filtered searches at 1,000 results.
func Head(token string) (any, error) {
	out, err := git.Command("rev-parse", "--verify", "HEAD^{commit}").Output()
	sha := strings.TrimSpace(string(out))
	if err != nil || !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(sha) {
		return nil, errors.New("ci --head needs a local commit")
	}
	data, err := gh.Fetch(token, "api", "repos/{owner}/{repo}/actions/runs?head_sha="+sha+"&per_page=100&exclude_pull_requests=true", "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}
	var pages []struct {
		Total int       `json:"total_count"`
		Runs  []headRun `json:"workflow_runs"`
	}
	if json.Unmarshal(data, &pages) != nil || len(pages) == 0 {
		return nil, gh.ErrData
	}
	runs := []headRun{}
	seen := map[int64]bool{}
	counts := map[string]int{"success": 0, "pending": 0, "failure": 0, "other": 0}
	for _, p := range pages {
		if p.Runs == nil {
			return nil, gh.ErrData
		}
		for _, r := range p.Runs {
			if r.ID <= 0 || r.Status == "" || seen[r.ID] {
				return nil, gh.ErrData
			}
			seen[r.ID] = true
			runs = append(runs, r)
			switch {
			case r.Status != "completed":
				counts["pending"]++
			case r.Conclusion == "success":
				counts["success"]++
			case slices.Contains([]string{"failure", "timed_out", "startup_failure"}, r.Conclusion):
				counts["failure"]++
			default:
				counts["other"]++
			}
		}
	}
	return map[string]any{"sha": sha, "runs": runs, "counts": counts, "total": pages[0].Total, "incomplete": len(runs) != pages[0].Total}, nil
}
