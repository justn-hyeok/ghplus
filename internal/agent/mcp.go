package agent

import (
	"bufio"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"strings"
)

type obj = map[string]any

// Only expose fixed queries. No argument can select another account or executable.
type tool struct {
	name, description string
	words             []string
	number            string
	required          bool
	flags             []string
}

func tools() []tool {
	var result []tool
	for _, s := range commands {
		if !s.ReadOnly || !s.SupportsJSON || s.Command == "schema" {
			continue
		}
		t := tool{name: "ghplus_" + strings.ReplaceAll(s.Command, " ", "_"), description: s.Description, words: strings.Fields(s.Command)}
		if s.Command == "dashboard" {
			t.words = nil
		}
		if len(s.Arguments) > 0 {
			t.number = s.Arguments[0].Name
			t.required = s.Arguments[0].Required
		}
		for _, flag := range s.Flags {
			if flag != "--json" && flag != "--all" {
				t.flags = append(t.flags, strings.TrimPrefix(flag, "--"))
			}
		}
		result = append(result, t)
	}
	return result
}

func (t tool) definition() obj {
	props := obj{}
	schema := obj{"type": "object", "properties": props, "additionalProperties": false}
	if t.number != "" {
		props[t.number] = obj{"type": "integer", "minimum": 1}
		if t.required {
			schema["required"] = []string{t.number}
		}
	}
	for _, flag := range t.flags {
		if name, ok := strings.CutSuffix(flag, " SECONDS"); ok {
			props[name] = obj{"type": "integer", "minimum": 1}
		} else {
			props[flag] = obj{"type": "boolean"}
		}
	}
	return obj{"name": t.name, "description": t.description, "inputSchema": schema, "annotations": obj{"readOnlyHint": true}}
}

func positive(raw json.RawMessage) bool {
	n, err := strconv.ParseUint(string(raw), 10, 64)
	return err == nil && n > 0
}

func (t tool) args(params map[string]json.RawMessage) ([]string, bool) {
	args := t.words
	if head, present := params["head"]; present && t.name == "ghplus_ci" {
		if len(params) != 1 || string(head) != "true" && string(head) != "false" {
			return nil, false
		}
		if string(head) == "true" {
			return []string{"ci", "--head", "--json"}, true
		}
		delete(params, "head")
	}
	id, ok := params[t.number]
	if ok {
		if t.number == "" || !positive(id) {
			return nil, false
		}
		args = append(args, string(id))
		delete(params, t.number)
	} else if t.required || t.number != "" && len(params) > 0 {
		return nil, false
	}
	for k, v := range params {
		if slices.Contains(t.flags, k+" SECONDS") && positive(v) {
			args = append(args, "--"+k, string(v))
			continue
		}
		if !slices.Contains(t.flags, k) || string(v) != "true" && string(v) != "false" {
			return nil, false
		}
		if string(v) == "true" {
			args = append(args, "--"+k)
		}
	}
	return append(args, "--json"), true
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type server struct {
	ready   bool
	query   func([]string) (any, error)
	problem func(error) any
}

func (s *server) handle(line []byte) any {
	var r request
	fail := func(code int, message string) obj {
		return obj{"jsonrpc": "2.0", "id": r.ID, "error": obj{"code": code, "message": message}}
	}
	if !json.Valid(line) {
		return fail(-32700, "Parse error")
	}
	if json.Unmarshal(line, &r) != nil || r.JSONRPC != "2.0" || r.Method == "" || (r.ID != nil && r.ID[0] != '"' && r.ID[0] != '-' && (r.ID[0] < '0' || r.ID[0] > '9')) {
		r.ID = nil
		return fail(-32600, "Invalid request")
	}
	if r.ID == nil {
		return nil
	}
	var result any
	switch r.Method {
	case "initialize":
		var init struct{ ProtocolVersion string }
		if json.Unmarshal(r.Params, &init) != nil {
			return fail(-32602, "Invalid parameters")
		}
		version := init.ProtocolVersion
		if !slices.Contains([]string{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25"}, version) {
			version = "2025-06-18"
		}
		result = obj{"protocolVersion": version, "serverInfo": obj{"name": "ghplus", "version": Version}, "capabilities": obj{"tools": obj{}}}
		s.ready = true
	case "ping":
		result = obj{}
	default:
		if !s.ready {
			return fail(-32002, "Initialize first")
		}
		switch r.Method {
		case "tools/list":
			var list []obj
			for _, t := range tools() {
				list = append(list, t.definition())
			}
			result = obj{"tools": list}
		case "tools/call":
			var call struct {
				Name      string
				Arguments map[string]json.RawMessage
			}
			if json.Unmarshal(r.Params, &call) != nil {
				return fail(-32602, "Invalid parameters")
			}
			for _, t := range tools() {
				if t.name != call.Name {
					continue
				}
				args, ok := t.args(call.Arguments)
				if !ok {
					return fail(-32602, "Invalid tool arguments")
				}
				value, err := s.query(args)
				if err != nil {
					value = s.problem(err)
				}
				data, _ := json.Marshal(value)
				result = obj{"content": []obj{{"type": "text", "text": string(data)}}, "isError": err != nil}
				break
			}
			if result == nil {
				return fail(-32602, "Unknown tool")
			}
		default:
			return fail(-32601, "Method not found")
		}
	}
	return obj{"jsonrpc": "2.0", "id": r.ID, "result": result}
}

// Serve newline-delimited JSON-RPC on stdio, one request at a time.
func Serve(in io.Reader, out io.Writer, query func([]string) (any, error), problem func(error) any) error {
	s := server{query: query, problem: problem}
	scan := bufio.NewScanner(in)
	scan.Buffer(nil, 1024*1024)
	enc := json.NewEncoder(out)
	for scan.Scan() {
		if response := s.handle(scan.Bytes()); response != nil {
			if err := enc.Encode(response); err != nil {
				return err
			}
		}
	}
	return scan.Err()
}
