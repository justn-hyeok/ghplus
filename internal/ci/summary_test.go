package ci

import "testing"

func TestInvalidJobs(t *testing.T) {
	for _, data := range []string{`{}`, `{"jobs":[5]}`} {
		if _, err := filterRun([]byte(data), true, "", "1"); err == nil {
			t.Fatal("invalid job accepted")
		}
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
