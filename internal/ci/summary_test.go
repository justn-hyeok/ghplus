package ci

import (
	"encoding/json"
	"testing"
)

func TestInvalidJobs(t *testing.T) {
	for _, data := range []string{`{}`, `[5]`} {
		run := runDetail{jobs: json.RawMessage(data)}
		if _, err := run.failedOnly(); err == nil {
			t.Fatal("invalid job accepted")
		}
		if _, err := run.summary("", "1"); err == nil {
			t.Fatal("invalid job accepted")
		}
	}
}

func TestFailedOnlyRetainsJob(t *testing.T) {
	const failedJob = `{"databaseId":9007199254740993,"conclusion":"failure","extra":true}`
	run := runDetail{fields: map[string]json.RawMessage{}, jobs: json.RawMessage(`[{"conclusion":"success"},` + failedJob + "]")}
	if _, err := run.failedOnly(); err != nil || string(run.fields["jobs"]) != "["+failedJob+"]" {
		t.Fatal(run.fields, err)
	}
}

func TestFailureHints(t *testing.T) {
	var hints failureHints
	for _, s := range []string{"sensitive detail: Process completed with exit ", "code 127\ncommand not found\n", "command not found\n"} {
		hints.Write([]byte(s))
	}
	if len(hints.matches) != 2 || hints.matches[0] != "Process completed with exit code 127" {
		t.Fatal(hints.matches)
	}
}
