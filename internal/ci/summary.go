package ci

import (
	"encoding/json"
	"regexp"
	"slices"

	"ghplus/internal/gh"
)

type step struct {
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
}
type job struct {
	step
	Steps []step `json:"steps"`
}

func failed(conclusion string) bool {
	switch conclusion {
	case "failure", "timed_out", "action_required", "startup_failure", "stale":
		return true
	}
	return false
}

// Retain raw job objects in failed-only mode so large IDs and timestamps survive.
func filterRun(data []byte, summary bool, token, id string) (any, error) {
	var run map[string]json.RawMessage
	var jobs []json.RawMessage
	if json.Unmarshal(data, &run) != nil || json.Unmarshal(run["jobs"], &jobs) != nil {
		return nil, gh.ErrData
	}
	filtered := []json.RawMessage{}
	failures := []map[string]any{}
	for _, raw := range jobs {
		var j job
		if json.Unmarshal(raw, &j) != nil {
			return nil, gh.ErrData
		}
		if !failed(j.Conclusion) {
			continue
		}
		filtered = append(filtered, raw)
		steps := []string{}
		for _, s := range j.Steps {
			if failed(s.Conclusion) {
				steps = append(steps, s.Name)
			}
		}
		failures = append(failures, map[string]any{"name": j.Name, "conclusion": j.Conclusion, "steps": steps})
	}
	if !summary {
		run["jobs"], _ = json.Marshal(filtered)
		return run, nil
	}
	result := map[string]any{"databaseId": run["databaseId"], "conclusion": run["conclusion"], "status": run["status"], "failedJobs": failures}
	if len(failures) > 0 {
		cmd := gh.Command("run", "view", id, "--log-failed")
		cmd.Env = append(cmd.Env, "GH_TOKEN="+token, "GH_PROMPT_DISABLED=1")
		var hints failureHints
		cmd.Stdout = &hints
		result["logsAvailable"] = cmd.Run() == nil
		result["errors"] = hints.matches
	}
	return result, nil
}

// Match only known diagnostics. Never copy arbitrary log lines into agent output.
var diagnostic = regexp.MustCompile(`(?i)process completed with exit code [0-9]{1,3}\b|expected [0-9]{1,3}, got [0-9]{1,3}\b|out of memory|permission denied|no space left on device|context deadline exceeded|command not found`)

type failureHints struct {
	tail    string
	matches []string
}

func (h *failureHints) Write(b []byte) (int, error) {
	text := h.tail + string(b)
	h.tail = text[max(0, len(text)-64):]
	for _, match := range diagnostic.FindAllString(text, 8) {
		if len(h.matches) < 8 && !slices.Contains(h.matches, match) {
			h.matches = append(h.matches, match)
		}
	}
	return len(b), nil
}
