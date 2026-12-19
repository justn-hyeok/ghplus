package gh

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
)

const jobFields = `
def common: {name,status,conclusion:(.conclusion // ""),
  startedAt:(.started_at // "0001-01-01T00:00:00Z"),
  completedAt:(.completed_at // "0001-01-01T00:00:00Z")};
.jobs | map(common + {databaseId:.id,url:.html_url,
  steps:((.steps // []) | map(common + {number}))})`

func WriteRunDetail(out io.Writer, id, token string) error {
	path := "repos/{owner}/{repo}/actions/runs/" + id
	fetch := func(args ...string) ([]byte, error) {
		c := Command(args...)
		c.Env = append(c.Env, "GH_TOKEN="+token)
		c.Stderr = os.Stderr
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
		return errors.Join(err, jobsErr)
	}
	var run map[string]json.RawMessage
	if err := json.Unmarshal(data, &run); err != nil {
		return err
	}
	if id := run["databaseId"]; id == nil || string(id) == "null" {
		return errors.New("missing workflow run ID")
	}

	// gh --paginate --jq emits one compact array per line. Join in place before writing anything.
	pages = bytes.TrimSpace(pages)
	if len(pages) == 0 {
		return errors.New("missing jobs response")
	}
	jobs := pages[:0]
	for len(pages) > 0 {
		page, rest, _ := bytes.Cut(pages, []byte("\n"))
		pages = rest
		page = bytes.TrimSpace(page)
		if len(page) < 2 || page[0] != '[' || !json.Valid(page) {
			return errors.New("invalid jobs page")
		}
		body := bytes.TrimSpace(page[1 : len(page)-1])
		if len(body) == 0 {
			continue
		}
		if len(jobs) > 0 {
			jobs = append(jobs, ',')
		}
		jobs = append(jobs, body...)
	}
	data = bytes.TrimSpace(data)
	header := append(data[:len(data)-1], `,"jobs":[`...)
	for _, part := range [][]byte{header, jobs, []byte("]}\n")} {
		if _, err := bytes.NewReader(part).WriteTo(out); err != nil {
			return err
		}
	}
	return nil
}
