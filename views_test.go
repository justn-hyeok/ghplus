package main

import (
	"slices"
	"strings"
	"testing"
)

func TestView(t *testing.T) {
	for _, tc := range []struct{ input, prefix string }{
		{"", "pr status"}, {"--json", "pr status --json"}, {"pr 42", "pr view 42 --json"},
		{"ci 7", "run view 7 --log-failed"}, {"ci 7 --json", "run view 7 --json"},
		{"mine", "search prs --author=@me --state=open"}, {"inbox", "api notifications --jq"},
	} {
		got, err := view(strings.Fields(tc.input))
		if err != nil || !strings.HasPrefix(strings.Join(got, " "), tc.prefix) {
			t.Errorf("%q: %v, %v", tc.input, got, err)
		}
	}
	for _, input := range []string{"pr list", "pr view 42 --json number", "api user", "issue list --json", "pr 7 --web", "inbox --json"} {
		want := strings.Fields(input)
		if input == "inbox --json" {
			want = []string{"api", "notifications"}
		}
		got, err := view(strings.Fields(input))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %v, %v", input, got, err)
		}
	}
	if _, err := view([]string{"ci", "oops"}); err == nil {
		t.Error("invalid run ID accepted")
	}
}
