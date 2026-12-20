package gh

import (
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
)

var ErrAuth = errors.New("no saved github.com login available for this account; check gh auth status")
var ErrRate = errors.New("GitHub rate limit reached; wait for reset")
var ErrQuery = errors.New("GitHub query failed")
var ErrData = errors.New("invalid GitHub response")

func Failure(err, fallback error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		text := strings.ToLower(string(exit.Stderr))
		switch {
		case strings.Contains(text, "rate limit"), strings.Contains(text, "http 429"):
			return ErrRate
		case strings.Contains(text, "http 401"):
			return ErrAuth
		}
	}
	return fallback
}

func Fetch(token string, args ...string) (json.RawMessage, error) {
	cmd := Command(args...)
	cmd.Env = append(cmd.Env, "GH_TOKEN="+token, "GH_PROMPT_DISABLED=1")
	b, err := cmd.Output()
	if err != nil {
		return nil, Failure(err, ErrQuery)
	}
	if !json.Valid(b) {
		return nil, ErrData
	}
	return b, nil
}
