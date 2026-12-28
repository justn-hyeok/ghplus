package agent

import "errors"

const Version = "0.4.0"

type Argument struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}
type Spec struct {
	Command      string     `json:"command"`
	Description  string     `json:"description"`
	Arguments    []Argument `json:"arguments"`
	Flags        []string   `json:"flags"`
	ReadOnly     bool       `json:"readOnly"`
	RequiresAuth bool       `json:"requiresAuth"`
	SupportsJSON bool       `json:"supportsJson"`
}

var commands = []Spec{
	{"dashboard", "PR dashboard (no arguments)", nil, []string{"--json"}, true, true, true},
	{"context", "Checkout, profile, current PR and latest CI. --local skips authentication and network access.", nil, []string{"--local", "--json"}, true, true, true},
	{"status", "Checkout context with Git author check. Use --json or --local.", nil, []string{"--json", "--local"}, true, true, true},
	{"switch", "Select a checkout profile", []Argument{{"name", "string", true}}, []string{"--dry-run", "--json"}, false, false, true},
	{"doctor --fix", "Repair an alias using the pinned login", nil, []string{"--dry-run", "--json"}, false, false, true},
	{"whoami", "Selected profile and login", nil, []string{"--json"}, true, false, true},
	{"doctor", "Check account and Git author, or all registered logins", nil, []string{"--json", "--all"}, true, true, true},
	{"profile list", "Registered profile aliases and logins", nil, []string{"--json"}, true, false, true},
	{"ready", "Assess a PR without merging. Check status, blockers and unknown.", []Argument{{"number", "integer", true}}, []string{"--json"}, true, true, true},
	{"pr", "Inspect a pull request", []Argument{{"number", "integer", true}}, []string{"--json", "--compact", "--review"}, true, true, true},
	{"ci", "List branch runs or inspect a run by ID", []Argument{{"runId", "integer", false}}, []string{"--json", "--failed-only", "--summary", "--wait", "--timeout SECONDS", "--head"}, true, true, true},
	{"mine", "Open pull requests by the selected login", nil, []string{"--json"}, true, true, true},
	{"inbox", "Unread notifications (first page)", nil, []string{"--json"}, true, true, true},
	{"schema", "Describe all commands or one command", []Argument{{"command", "string", false}}, nil, true, false, true},
	{"agent install", "Install a local agent skill", []Argument{{"target", "string", false}}, nil, false, false, false},
	{"mcp", "Serve read-only tools over stdio", nil, nil, true, false, false},
	{"profile route", "Set a default profile for an origin owner or owner/repo", []Argument{{"target", "string", true}, {"name", "string", true}}, nil, false, false, false},
	{"profile unroute", "Remove an origin default", []Argument{{"target", "string", true}}, nil, false, false, false},
	{"profile routes", "List origin defaults and pinned logins", nil, nil, true, false, false},
	{"profile add", "Register a saved login", []Argument{{"name", "string", true}, {"login", "string", false}}, nil, false, true, false},
	{"profile import", "Register saved GitHub.com logins as profiles", nil, []string{"--dry-run", "--json"}, false, true, true},
	{"profile rename", "Rename a local profile", []Argument{{"old", "string", true}, {"new", "string", true}}, nil, false, false, false},
	{"profile remove", "Remove a local profile", []Argument{{"name", "string", true}}, nil, false, false, false},
	{"use", "Bind the checkout (alias: init)", []Argument{{"name", "string", true}}, nil, false, false, false},
	{"unbind", "Clear the checkout binding", nil, nil, false, false, false},
}

func Schema(name string) (any, error) {
	if name == "" {
		return map[string]any{"version": Version, "commands": commands, "profileOverride": "--profile NAME", "loginGuard": "--expect-login LOGIN"}, nil
	}
	for _, s := range commands {
		if s.Command == name {
			return s, nil
		}
	}
	return nil, errors.New("unknown schema command")
}
