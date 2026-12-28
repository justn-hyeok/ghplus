package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestMCP(t *testing.T) {
	var s server
	s.query = func(args []string) (any, error) {
		if strings.Join(args, " ") == "ci 7 --summary --json" {
			return nil, errors.New("offline")
		}
		return strings.Join(args, " "), nil
	}
	s.problem = func(err error) any { return err.Error() }
	for _, tc := range [][2]string{
		{`{`, "-32700"}, {`[]`, "-32600"},
		{`"method":"tools/list"`, "-32002"},
		{`"method":"initialize","params":1`, "-32602"},
		{`"method":"initialize","params":{"protocolVersion":"unknown"}`, "2025-06-18"},
		{`"method":"initialize","params":{"protocolVersion":"2025-11-25"}`, "2025-11-25"},
		{`"method":"ping"`, `"result":{}`},
		{`"method":"tools/list"`, "ghplus_context"},
		{`"method":"resources/list"`, "-32601"},
		{`"method":"tools/call","params":1`, "-32602"},
		{`"method":"tools/call","params":{"name":"ghplus_switch"}`, "Unknown tool"},
		{`"method":"tools/call","params":{"name":"ghplus_doctor","arguments":{"fix":true}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_exec"}`, "Unknown tool"},
		{`"method":"tools/call","params":{"name":"ghplus_pr"}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_pr","arguments":{"number":"--help"}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_whoami","arguments":{"profile":"other"}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_context","arguments":{"local":true}}`, "context --local --json"},
		{`"method":"tools/call","params":{"name":"ghplus_status","arguments":{"local":true}}`, "status --local --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ready","arguments":{"number":42}}`, "ready 42 --json"},
		{`"method":"tools/call","params":{"name":"ghplus_pr","arguments":{"number":42,"review":true}}`, "pr 42 --review --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"head":1}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"head":true,"runId":7}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"head":false}}`, "ci --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"head":true}}`, "ci --head --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"runId":7,"wait":true}}`, "ci 7 --wait --json"},
		{`"method":"tools/list"`, `"timeout":{"minimum":1,"type":"integer"}`},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"runId":7,"timeout":600}}`, "ci 7 --timeout 600 --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"runId":7,"timeout":true}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"runId":7,"timeout":0}}`, "Invalid tool arguments"},
		{`"method":"tools/call","params":{"name":"ghplus_pr","arguments":{"number":42,"compact":true}}`, "pr 42 --compact --json"},
		{`"method":"tools/call","params":{"name":"ghplus_ci","arguments":{"runId":7,"summary":true}}`, `"isError":true`},
	} {
		line := tc[0]
		if strings.HasPrefix(line, `"method"`) {
			line = `{"jsonrpc":"2.0","id":42,` + line + "}"
		}
		out, _ := json.Marshal(s.handle([]byte(line)))
		if !bytes.Contains(out, []byte(tc[1])) {
			t.Errorf("%s -> %s", line, out)
		}
		if bytes.Contains(out, []byte("ghplus_agent")) {
			t.Error("installation tool exposed")
		}
	}
}

func TestMCPTransport(t *testing.T) {
	input := `{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","method":"ping","id":"ok"}
`
	var buf bytes.Buffer
	if err := Serve(strings.NewReader(input), &buf, nil, nil); err != nil || strings.Count(buf.String(), "\n") != 1 || !strings.Contains(buf.String(), `"id":"ok"`) {
		t.Fatal(buf.String(), err)
	}
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	if err := Serve(strings.NewReader(input), w, nil, nil); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestMCPToolBoundary(t *testing.T) {
	for _, tool := range tools() {
		if tool.name != "ghplus_pr" {
			continue
		}
		for _, arg := range []string{"0", "18446744073709551616", "-1", "1.2", "null", `"42"`} {
			if _, ok := tool.args(map[string]json.RawMessage{"number": json.RawMessage(arg)}); ok {
				t.Fatal(arg)
			}
		}
		return
	}
	t.Fatal("missing PR tool")
}
