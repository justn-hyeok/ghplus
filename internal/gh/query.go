package gh

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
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
	return FetchContext(context.Background(), token, args...)
}

func FetchContext(ctx context.Context, token string, args ...string) (json.RawMessage, error) {
	cmd := authenticatedCommand(ctx, token, args...)
	if ctx.Done() != nil {
		cmd.WaitDelay = time.Second // A killed gh wrapper can leave a child holding the output pipe.
	}
	b, err := cmd.Output()
	if err != nil {
		return nil, Failure(err, ErrQuery)
	}
	if !json.Valid(b) {
		return nil, ErrData
	}
	return b, nil
}

func ValidID(s string) bool {
	id, err := strconv.ParseUint(s, 10, 64)
	return err == nil && id > 0
}

func First(token, repo string, args ...string) (map[string]json.RawMessage, error) {
	raw, err := Fetch(token, append(args, "--repo", repo, "--limit", "1")...)
	if err != nil {
		return nil, err
	}
	var rows []map[string]json.RawMessage
	if json.Unmarshal(raw, &rows) != nil {
		return nil, ErrData
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}
