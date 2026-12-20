package ci

import (
	"bytes"
	"encoding/json"
	"testing"
)

func BenchmarkFilterRun(b *testing.B) {
	const job = `{"databaseId":9007199254740993,"name":"build","conclusion":"success","steps":[{"name":"test","conclusion":"success"}]}`
	jobs := append([]byte("["), bytes.Repeat([]byte(job+","), 199)...)
	jobs = append(jobs, job+"]"...)
	run := runDetail{fields: map[string]json.RawMessage{"databaseId": []byte("42"), "status": []byte(`"completed"`), "conclusion": []byte(`"success"`)}, jobs: jobs}
	for _, summary := range []bool{true, false} {
		name := "failed-only"
		if summary {
			name = "summary"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var v any
				var err error
				if summary {
					v, err = run.summary("", "42")
				} else {
					v, err = run.failedOnly()
				}
				if err != nil {
					b.Fatal(err)
				}
				if out, err := json.Marshal(v); err != nil || !bytes.Contains(out, []byte("[]")) {
					b.Fatal(string(out), err)
				}
			}
		})
	}
}
