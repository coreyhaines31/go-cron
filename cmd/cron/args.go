package main

import (
	"fmt"
	"strings"
)

const version = "0.1.0"

const topUsage = "cron <COMMAND>"

const topHelp = `Parse cron expressions, list their run times and describe them. Never runs anything.

Usage: cron <COMMAND>

Commands:
  next      List the next run times of an expression.
  prev      List the run times before a time, latest first.
  validate  Check an expression and show what it expands to.
  describe  Describe an expression in plain English.

Options:
  -h, --help     Print help
  -V, --version  Print version

Expressions: 5 fields (minute hour day-of-month month day-of-week), 6 fields with seconds first,
or @yearly, @annually, @monthly, @weekly, @daily, @midnight, @hourly. When both day fields are
restricted, a day matches if either matches (Vixie cron). Times have no zone: UTC or local wall time.

Examples:
  cron next "*/15 9-17 * * MON-FRI" --from 2026-12-26T08:00:00 --count 5
  cron prev "0 0 1 * *" --from 2026-12-26T08:00:00
  cron validate "0 0 1 * *"
  cron describe "@daily" --json

Exit status: 0 on success, 1 for an invalid expression or time or when no run is found,
2 for a usage error.
`

// command describes one subcommand. Only next and prev take --from and --count.
type command struct {
	name     string
	runs     bool
	defCount uint64
	help     string
}

var commands = []command{
	{name: "next", runs: true, defCount: 5, help: `List the next run times of an expression.

Usage: cron next [OPTIONS] <EXPR>

Arguments:
  <EXPR>  A cron expression such as "*/15 9-17 * * MON-FRI" or "@daily"

Options:
      --from <TIME>    Start time, YYYY-MM-DDTHH:MM[:SS] in UTC or local wall time (default: now,
                       UTC)
      --count <COUNT>  How many run times to list (1 to 1000) [default: 5]
      --json           Print JSON instead of text
  -h, --help           Print help
`},
	{name: "prev", runs: true, defCount: 1, help: `List the run times before a time, latest first.

Usage: cron prev [OPTIONS] <EXPR>

Arguments:
  <EXPR>  A cron expression

Options:
      --from <TIME>    List runs before this time, YYYY-MM-DDTHH:MM[:SS] (default: now, UTC)
      --count <COUNT>  How many run times to list (1 to 1000) [default: 1]
      --json           Print JSON instead of text
  -h, --help           Print help
`},
	{name: "validate", help: `Check an expression and show what it expands to.

Usage: cron validate [OPTIONS] <EXPR>

Arguments:
  <EXPR>  A cron expression

Options:
      --json  Print JSON instead of text
  -h, --help  Print help
`},
	{name: "describe", help: `Describe an expression in plain English.

Usage: cron describe [OPTIONS] <EXPR>

Arguments:
  <EXPR>  A cron expression

Options:
      --json  Print JSON instead of text
  -h, --help  Print help
`},
}

func (c *command) usage() string { return "cron " + c.name + " [OPTIONS] <EXPR>" }

// longNames are the long options of c in declaration order, the candidates for a suggestion.
func (c *command) longNames() []string {
	if c.runs {
		return []string{"from", "count", "json"}
	}
	return []string{"json"}
}

// invocation is a parsed command line.
type invocation struct {
	cmd   *command
	expr  string
	from  *string
	count uint64
	json  bool
}

func usageError(usage, message string) *outcome {
	return &outcome{stderr: "error: " + message + "\n\nUsage: " + usage + "\n\nFor more information, try '--help'.\n", code: 2}
}

// unknownFlag is the error for a token that names no option. candidates are the long names
// that may be suggested; operands says whether "--" would have made the token an operand.
func unknownFlag(usage, flag string, candidates []string, operands bool) *outcome {
	msg := fmt.Sprintf("unexpected argument '%s' found", flag)
	bare := strings.TrimLeft(flag, "-")
	if s, ok := suggest(bare, candidates, flag != "--"+bare); ok {
		msg += fmt.Sprintf("\n\n  tip: a similar argument exists: '--%s'", s)
	} else if operands {
		msg += fmt.Sprintf("\n\n  tip: to pass '%s' as a value, use '-- %s'", flag, flag)
	}
	return usageError(usage, msg)
}

func unexpectedValue(usage, flag, value string) *outcome {
	return usageError(usage, fmt.Sprintf("unexpected value '%s' for '%s' found; no more were expected", value, flag))
}

// splitLong splits "--name=value" into "--name" and "value". A token with nothing between the
// dashes and "=" stays whole.
func splitLong(tok string) (name, value string, hasValue bool) {
	if i := strings.IndexByte(tok, '='); i > 2 {
		return tok[:i], tok[i+1:], true
	}
	return tok, "", false
}

// shortCluster reads "-abc". It returns the first help or version request in the cluster, or
// an error for the first letter that is neither.
func shortCluster(usage, help, tok string, candidates []string, operands bool) (*outcome, *outcome) {
	var early *outcome
	for _, r := range tok[1:] {
		switch r {
		case 'h', 'V':
			if early == nil {
				early = earlyExit(r == 'V', help)
			}
		default:
			return nil, unknownFlag(usage, "-"+string(r), candidates, operands)
		}
	}
	return early, nil
}

// earlyExit prints the version or the help text.
func earlyExit(versionRequested bool, help string) *outcome {
	if versionRequested {
		return &outcome{stdout: version + "\n"}
	}
	return &outcome{stdout: help}
}

// parseArgs reads the command line (without the program name) the way Blood's cli package does
// for this tool. When the line ends before running, it returns the help or version text (code 0)
// or a usage error (code 2) instead. Options may come before or after EXPR, "--" ends options,
// and --help or --version stops reading at once.
func parseArgs(args []string) (*invocation, *outcome) {
	for i := 0; i < len(args); i++ {
		tok := args[i]
		switch {
		case tok == "--":
			if i+1 < len(args) {
				return nil, usageError(topUsage, fmt.Sprintf("unexpected argument '%s' found", args[i+1]))
			}
		case strings.HasPrefix(tok, "--"):
			name, value, hasValue := splitLong(tok)
			if name != "--help" && name != "--version" {
				return nil, unknownFlag(topUsage, name, nil, false)
			}
			if hasValue {
				return nil, unexpectedValue(topUsage, name, value)
			}
			return nil, earlyExit(name == "--version", topHelp)
		case len(tok) > 1 && tok[0] == '-':
			early, err := shortCluster(topUsage, topHelp, tok, nil, false)
			if err != nil {
				return nil, err
			}
			if early != nil {
				return nil, early
			}
		default:
			for c := range commands {
				if commands[c].name == tok {
					return parseCommand(&commands[c], args[i+1:])
				}
			}
			msg := fmt.Sprintf("unrecognized subcommand '%s'", tok)
			names := make([]string, len(commands))
			for c := range commands {
				names[c] = commands[c].name
			}
			if s, ok := suggest(tok, names, false); ok {
				msg += fmt.Sprintf("\n\n  tip: a similar subcommand exists: '%s'", s)
			}
			return nil, usageError(topUsage, msg)
		}
	}
	return nil, usageError(topUsage, "'cron' requires a subcommand but one was not provided")
}

func parseCommand(c *command, args []string) (*invocation, *outcome) {
	inv := &invocation{cmd: c, count: c.defCount}
	usage := c.usage()
	names := c.longNames()
	var count *string
	haveExpr, operandsOnly := false, false
	for i := 0; i < len(args); i++ {
		tok := args[i]
		switch {
		case !operandsOnly && tok == "--":
			operandsOnly = true
		case !operandsOnly && strings.HasPrefix(tok, "--"):
			name, value, hasValue := splitLong(tok)
			switch {
			case name == "--help" || name == "--version":
				if hasValue {
					return nil, unexpectedValue(usage, name, value)
				}
				return nil, earlyExit(name == "--version", c.help)
			case name == "--json":
				if hasValue {
					return nil, unexpectedValue(usage, name, value)
				}
				inv.json = true
			case c.runs && (name == "--from" || name == "--count"):
				display := "--from <TIME>"
				target := &inv.from
				if name == "--count" {
					display, target = "--count <COUNT>", &count
				}
				if !hasValue {
					if i+1 >= len(args) {
						return nil, usageError(usage, fmt.Sprintf("a value is required for '%s' but none was supplied", display))
					}
					i++
					value = args[i]
				}
				if *target != nil {
					return nil, usageError(usage, fmt.Sprintf("the argument '%s' cannot be used multiple times", display))
				}
				*target = &value
			default:
				return nil, unknownFlag(usage, name, names, true)
			}
		case !operandsOnly && len(tok) > 1 && tok[0] == '-':
			early, err := shortCluster(usage, c.help, tok, names, true)
			if err != nil {
				return nil, err
			}
			if early != nil {
				return nil, early
			}
		case haveExpr:
			return nil, usageError(usage, fmt.Sprintf("unexpected argument '%s' found", tok))
		default:
			inv.expr, haveExpr = tok, true
		}
	}
	if !haveExpr {
		return nil, usageError(usage, "the following required arguments were not provided:\n  <EXPR>")
	}
	if count != nil {
		n, why := parseCount(*count)
		if why != "" {
			return nil, usageError(usage, fmt.Sprintf("invalid value '%s' for '--count <COUNT>': %s", *count, why))
		}
		inv.count = n
	}
	return inv, nil
}

// parseCount reads a decimal number with an optional leading +, or says why it cannot. It reads
// left to right, so an overflow is reported before a later stray character.
func parseCount(s string) (uint64, string) {
	digits := strings.TrimPrefix(s, "+")
	if digits == "" {
		return 0, "expected a number"
	}
	var n uint64
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, "expected a number"
		}
		d := uint64(c - '0')
		if n > (^uint64(0)-d)/10 {
			return 0, "expected a number at most 18446744073709551615"
		}
		n = n*10 + d
	}
	return n, ""
}

// suggest returns the candidate closest to query within the edit budget for its length: none up
// to two bytes, two edits up to six, three beyond. Ties keep the earlier candidate. The query
// itself is offered only when allowExact is set (an unknown flag whose dashes were wrong).
func suggest(query string, candidates []string, allowExact bool) (string, bool) {
	const maxLen = 64
	if query == "" || len(query) > maxLen {
		return "", false
	}
	limit := 3
	switch {
	case len(query) <= 2:
		limit = 0
	case len(query) <= 6:
		limit = 2
	}
	if limit == 0 && !allowExact {
		return "", false
	}
	best, found := limit+1, ""
	for _, c := range candidates {
		if c == "" || len(c) > maxLen || (!allowExact && c == query) {
			continue
		}
		if d := osaDistance(c, query); d <= limit && d < best {
			best, found = d, c
		}
	}
	return found, found != ""
}

// osaDistance is the optimal string alignment distance between a and b: the fewest byte
// insertions, deletions, substitutions and adjacent transpositions that turn one into the other.
func osaDistance(a, b string) int {
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d := min(prev[j-1]+cost, prev[j]+1, cur[j-1]+1)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d = min(d, prev2[j-2]+1)
			}
			cur[j] = d
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(b)]
}
