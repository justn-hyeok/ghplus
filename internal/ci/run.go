package ci

import (
	"encoding/json"

	"ghplus/internal/gh"
)

type Options struct{ Wait, FailedOnly, Summary bool }

func Run(token, id string, opts Options) (any, error) {
	if opts.Wait {
		cmd := gh.AuthenticatedCommand(token, "run", "watch", id, "--interval", "10", "--compact")
		if err := cmd.Run(); err != nil {
			return nil, gh.Failure(err, gh.ErrQuery)
		}
	}
	run, err := fetchRun(id, token)
	if err != nil {
		return nil, gh.Failure(err, gh.ErrQuery)
	}
	if opts.Wait {
		var status, conclusion string
		if json.Unmarshal(run.fields["status"], &status) != nil || status != "completed" || json.Unmarshal(run.fields["conclusion"], &conclusion) != nil || conclusion == "" {
			return nil, gh.ErrData
		}
	}
	if opts.Summary {
		return run.summary(token, id)
	}
	if opts.FailedOnly {
		return run.failedOnly()
	}
	// Keep the original field order and exact numeric values in the full view.
	out := make(json.RawMessage, 0, len(run.header)+len(run.jobs)+8)
	out = append(out, run.header[:len(run.header)-1]...)
	out = append(out, `,"jobs":`...)
	out = append(out, run.jobs...)
	return append(out, '}'), nil
}
