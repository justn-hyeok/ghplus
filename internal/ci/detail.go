package ci

import (
	"bytes"
	"encoding/json"
	"errors"

	"ghplus/internal/gh"
)

const jobFields = `
def common: {name,status,conclusion:(.conclusion // ""),
  startedAt:(.started_at // "0001-01-01T00:00:00Z"),
  completedAt:(.completed_at // "0001-01-01T00:00:00Z")};
.jobs | map(common + {databaseId:.id,url:.html_url,
  steps:((.steps // []) | map(common + {number}))})`

const runsPath = "repos/{owner}/{repo}/actions/runs/"

type runDetail struct {
	header json.RawMessage
	fields map[string]json.RawMessage
	jobs   json.RawMessage
}

func fetchRun(id, token string) (*runDetail, error) {
	path := runsPath + id
	fetch := func(args ...string) ([]byte, error) {
		c := gh.AuthenticatedCommand(token, args...)
		return c.Output()
	}
	var pages []byte
	var jobsErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		pages, jobsErr = fetch("api", path+"/jobs?per_page=100", "--paginate", "--jq", jobFields)
	}()
	data, err := fetch("run", "view", id, "--json", "databaseId,workflowName,status,conclusion,url")
	<-done
	if err != nil || jobsErr != nil {
		return nil, errors.Join(err, jobsErr)
	}
	var run map[string]json.RawMessage
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, err
	}
	if id := run["databaseId"]; id == nil || string(id) == "null" {
		return nil, errors.New("missing workflow run ID")
	}

	// gh --paginate --jq emits one compact array per line. Reuse the first opening bracket and join pages in place.
	pages = bytes.TrimSpace(pages)
	if len(pages) == 0 {
		return nil, errors.New("missing jobs response")
	}
	jobs := pages[:1]
	for len(pages) > 0 {
		page, rest, _ := bytes.Cut(pages, []byte("\n"))
		pages = rest
		page = bytes.TrimSpace(page)
		if len(page) < 2 || page[0] != '[' || !json.Valid(page) {
			return nil, errors.New("invalid jobs page")
		}
		body := bytes.TrimSpace(page[1 : len(page)-1])
		if len(body) == 0 {
			continue
		}
		if len(jobs) > 1 {
			jobs = append(jobs, ',')
		}
		jobs = append(jobs, body...)
	}
	return &runDetail{header: bytes.TrimSpace(data), fields: run, jobs: append(jobs, ']')}, nil
}
