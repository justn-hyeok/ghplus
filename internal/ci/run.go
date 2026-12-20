package ci

import (
	"bytes"
	"encoding/json"

	"ghplus/internal/gh"
)

type Options struct{ Wait, FailedOnly, Summary bool }

func Run(token, id string, opts Options) (any, error) {
	if opts.Wait {
		cmd := gh.Command("run", "watch", id, "--interval", "10", "--compact")
		cmd.Env = append(cmd.Env, "GH_TOKEN="+token, "GH_PROMPT_DISABLED=1")
		if err := cmd.Run(); err != nil {
			return nil, gh.Failure(err, gh.ErrQuery)
		}
	}
	var out bytes.Buffer
	if err := writeRunDetail(&out, id, token); err != nil {
		return nil, gh.Failure(err, gh.ErrQuery)
	}
	if opts.Wait {
		var run struct{ Status, Conclusion string }
		if json.Unmarshal(out.Bytes(), &run) != nil || run.Status != "completed" || run.Conclusion == "" {
			return nil, gh.ErrData
		}
	}
	if opts.FailedOnly || opts.Summary {
		return filterRun(out.Bytes(), opts.Summary, token, id)
	}
	return json.RawMessage(out.Bytes()), nil
}
