package cli

import (
	"errors"
	"slices"
	"strings"
	"time"

	"ghplus/internal/gh"
	"ghplus/internal/profile"
)

const Help = `ghplus — use a GitHub.com account per repository

  ghplus --ghplus-version           Show ghplus version (version and --version go to gh)
  ghplus profile add NAME [LOGIN]   Register an existing gh login (default: active)
  ghplus profile import [--dry-run] [--json]  Register saved GitHub.com logins
  ghplus profile rename OLD NEW     Rename a saved profile
  ghplus profile remove NAME        Remove a local alias without logging out
  ghplus profile route OWNER[/REPO] NAME  Set a default for GitHub.com origin
  ghplus profile routes             List defaults and pinned logins
  ghplus profile unroute OWNER[/REPO]  Remove a default
  ghplus profile list               Show aliases and logins
  ghplus init NAME | use NAME       Bind this checkout to a profile
  ghplus switch NAME [--dry-run] [--json]  Select a checkout profile
  ghplus doctor --fix [--dry-run] [--json]  Repair a renamed alias by pinned login
  ghplus status --json [--local]    Checkout context and Git author check
  ghplus unbind                     Clear this checkout’s local binding
  ghplus whoami                     Show local profile and login (offline)
  ghplus doctor [--all]             Check Git identity or verify all profiles
  ghplus [--profile NAME] [--expect-login LOGIN] [COMMAND]
  ghplus pr NUMBER --review         Files, open threads and merge checks as JSON
  ghplus ready NUMBER               Conservative PR readiness as JSON
  ghplus ci RUN_ID --wait [--timeout SECONDS]  Wait for completion and return JSON

  (no command)   PR dashboard
  pr NUMBER      PR overview
  ci --head      Summarize Actions runs for the checked-out commit as JSON
  ci [RUN_ID]    Branch runs or failed logs
  mine | inbox   My PRs or notifications

  context [--local]     Checkout, account, PR and CI as JSON
  schema [COMMAND]      Inspect machine-readable command definitions
  agent install [agents|codex|claude]  Install the ghplus skill
  mcp                   Start the read-only stdio server

Use --json with shortcuts, profile list, whoami or doctor.
Use pr NUMBER --compact or ci RUN_ID --summary / --failed-only for less output.
Other commands go to gh. Use -- to bypass shortcuts.`

const ciHelp = `ghplus ci [--json]                 List runs for the current branch
ghplus ci --head [--json]          Summarize runs for the current commit as JSON
ghplus ci RUN_ID                   Show failed logs
ghplus ci RUN_ID [--json] [--failed-only | --summary] [--wait [--timeout SECONDS]]

  --json          Show run details and jobs as JSON for a run ID
  --failed-only   Limit JSON to failed jobs
  --summary       Summarize failures as JSON
  --wait          Wait for completion and return JSON
  --timeout       Limit --wait to positive whole seconds (default unlimited, exit 124 on timeout)`

func localGH(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "version", "--version":
		return len(args) == 1
	case "completion":
		return true
	case "alias":
		return len(args) == 2 && args[1] == "list"
	case "config":
		return len(args) >= 2 && (args[1] == "get" || args[1] == "list")
	}
	return false
}

func infoCommand(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	if args[0] == "--" && localGH(args[1:]) {
		return args[1:]
	}
	if args[0] == "help" || localGH(args) {
		return args
	}
	last := args[len(args)-1]
	if last != "-h" && last != "--help" {
		return nil
	}
	// Never forward an arbitrary command without its profile when a flag value looks like help.
	for _, word := range args[:len(args)-1] {
		if strings.HasPrefix(word, "-") && !(isShortcut(args) && (word == "--json" || word == "--all")) {
			return nil
		}
	}
	return append([]string{"help"}, args[:len(args)-1]...)
}

type action int

const (
	forward action = iota
	showHelp
	showVersion
	offline
	manage
	importLogins
	attach
	repair
	statusView
	detach
	who
	diagnose
	diagnoseAll
	branchRuns
	headRuns
	runJobs
	reviewPR
	readyPR
	inspect
	describe
	installSkill
	serve
	listProfiles
)

type command struct {
	action     action
	name       string
	expected   string
	wait       bool
	timeout    time.Duration
	args       []string
	json       bool
	local      bool
	dryRun     bool
	summary    bool
	failedOnly bool
	compact    bool
}

func parseCommand(args []string) (command, error) {
	var c command
	for len(args) > 0 && (args[0] == "--profile" || args[0] == "--expect-login") {
		if args[0] == "--expect-login" {
			if len(args) < 2 || c.expected != "" || !profile.ValidLogin(args[1]) {
				return c, errors.New("expected one GitHub login")
			}
			c.expected, args = args[1], args[2:]
			continue
		}
		if len(args) < 2 || args[1] == "" || c.name != "" {
			return c, errors.New("expected profile name")
		}
		c.name, args = args[1], args[2:]
	}
	c, err := parseAction(c, args)
	if err == nil && c.expected != "" {
		switch c.action {
		case forward, branchRuns, headRuns, runJobs, reviewPR, readyPR, who, diagnose, inspect, statusView:
		default:
			return c, errors.New("--expect-login requires a single-profile command")
		}
	}
	return c, err
}

func parseAction(c command, args []string) (command, error) {
	if slices.Equal(args, []string{"--ghplus-version"}) {
		c.action = showVersion
		return c, nil
	}
	if info := infoCommand(args); info != nil {
		c.action, c.args = offline, info
		if info[0] == "help" && (len(info) == 1 || isShortcut(info[1:])) {
			c.action = showHelp
		}
		return c, nil
	}
	c.args = args
	if len(args) == 0 {
		return shortcut(c)
	}
	switch args[0] {
	case "ready":
		c.json = true
		if (len(args) != 2 && !(len(args) == 3 && args[2] == "--json")) || !gh.ValidID(args[1]) {
			return c, errors.New("usage: ghplus ready NUMBER [--json]")
		}
		c.action = readyPR
	case "schema":
		c.action, c.json, c.args = describe, true, args[1:]
		if args[len(args)-1] == "--json" {
			c.args = args[1 : len(args)-1]
		}
	case "agent":
		if c.name != "" || len(args) < 2 || args[1] != "install" || len(args) > 3 || len(args) == 3 && !slices.Contains([]string{"agents", "codex", "claude"}, args[2]) {
			return c, errors.New("usage: ghplus agent install [agents|codex|claude]")
		}
		c.action, c.args = installSkill, args[2:]
	case "mcp":
		if len(args) != 1 {
			return c, errors.New("usage: ghplus mcp")
		}
		c.action = serve
	case "context", "status":
		if args[0] == "status" && !slices.Contains(args, "--json") && !slices.Contains(args, "--local") {
			return c, nil
		}
		c.action, c.json = inspect, true
		if args[0] == "status" {
			c.action = statusView
		}
		for _, flag := range args[1:] {
			if flag == "--local" {
				c.local = true
			} else if flag != "--json" {
				return c, errors.New("usage: ghplus " + args[0] + " [--local] [--json]")
			}
		}
	case "--":
		c.args = args[1:]
	case "switch":
		if len(args) < 2 || !profile.ValidName(args[1]) {
			return c, errors.New("usage: ghplus switch NAME [--dry-run] [--json]")
		}
		c.action, c.args = attach, args[1:2]
		return bindingFlags(c, args[2:])
	case "profile", "init", "use", "unbind":
		if c.name != "" {
			return c, errors.New("--profile cannot change profiles or checkout bindings")
		}
		c.args = args[1:]
		switch args[0] {
		case "profile":
			c.action = manage
			if len(c.args) > 0 && c.args[0] == "import" {
				c.action = importLogins
				c.args = c.args[1:]
				if i := slices.Index(c.args, "--json"); i >= 0 {
					c.json = true
					c.args = slices.Delete(slices.Clone(c.args), i, i+1)
				}
				if len(c.args) > 0 && !slices.Equal(c.args, []string{"--dry-run"}) {
					return c, errors.New("usage: ghplus profile import [--dry-run] [--json]")
				}
			} else if slices.Equal(c.args, []string{"list", "--json"}) {
				c.action, c.json = listProfiles, true
			}
		case "unbind":
			if len(args) != 1 {
				return c, errors.New("usage: ghplus unbind")
			}
			c.action = detach
		default:
			if len(args) != 2 {
				return c, errors.New("usage: ghplus use NAME")
			}
			c.action = attach
		}
	case "doctor":
		if i := slices.Index(args, "--fix"); i >= 0 {
			c.action = repair
			return bindingFlags(c, slices.Delete(slices.Clone(args), i, i+1)[1:])
		}
		if i := slices.Index(args, "--json"); i >= 0 {
			c.json = true
			args = slices.Delete(slices.Clone(args), i, i+1)
		}
		c.action = diagnose
		if len(args) == 2 && args[1] == "--all" && c.name == "" {
			c.action = diagnoseAll
		} else if len(args) != 1 {
			return c, errors.New("usage: ghplus doctor [--all]")
		}
	case "whoami":
		c.json = len(args) == 2 && args[1] == "--json"
		if len(args) != 1 && !c.json {
			return c, errors.New("usage: ghplus whoami")
		}
		c.action = who
	default:
		if args[0] != "auth" {
			return shortcut(c)
		}
	}
	if c.action == forward && len(c.args) > 0 && c.args[0] == "auth" {
		return c, errors.New("manage authentication directly with gh auth")
	}
	return c, nil
}

func isShortcut(args []string) bool {
	switch args[0] {
	case "ready", "switch", "context", "agent", "mcp", "schema", "profile", "init", "use", "unbind", "whoami", "doctor", "ci", "mine", "inbox":
		return true
	case "pr":
		return len(args) > 1 && gh.ValidID(args[1])
	}
	return false
}

func bindingFlags(c command, flags []string) (command, error) {
	if c.name != "" {
		return c, errors.New("--profile cannot change checkout bindings")
	}
	for _, flag := range flags {
		switch {
		case flag == "--json" && !c.json:
			c.json = true
		case flag == "--dry-run" && !c.dryRun:
			c.dryRun = true
		default:
			return c, errors.New("expected optional --dry-run and --json flags")
		}
	}
	return c, nil
}
