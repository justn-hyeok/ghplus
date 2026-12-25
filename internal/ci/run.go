package ci

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"ghplus/internal/gh"
)

var ErrTimeout = errors.New("timed out before the workflow run completed")

var pollInterval = 10 * time.Second

type Options struct {
	Wait, FailedOnly, Summary bool
	Timeout                   time.Duration // Zero waits without a limit.
}

// wait polls the run itself because gh run watch needs checks:read, which fine-grained tokens cannot have.
func wait(token, id string, timeout time.Duration) error {
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	for {
		data, err := gh.FetchContext(ctx, token, "api", runsPath+id, "--jq", "{status}")
		if err != nil {
			if ctx.Err() != nil {
				return ErrTimeout
			}
			return err
		}
		var run struct{ Status string }
		if json.Unmarshal(data, &run) != nil || run.Status == "" {
			return gh.ErrData
		}
		if run.Status == "completed" {
			return nil
		}
		select {
		case <-ctx.Done():
			return ErrTimeout
		case <-time.After(pollInterval):
		}
	}
}

func Run(token, id string, opts Options) (any, error) {
	if opts.Wait {
		if err := wait(token, id, opts.Timeout); err != nil {
			return nil, err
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
