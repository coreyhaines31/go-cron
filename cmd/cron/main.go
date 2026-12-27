// Command cron parses cron expressions, lists their run times and describes them. It never runs
// anything.
//
//	cron next EXPR [--from TIME] [--count N] [--json]
//	cron prev EXPR [--from TIME] [--count N] [--json]
//	cron validate EXPR [--json]
//	cron describe EXPR [--json]
//
// Exit status: 0 on success, 1 for an invalid expression or time or when no run is found, 2 for
// a usage error.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	cron "github.com/coreyhaines31/go-cron"
)

// maxCount is the most run times one command lists.
const maxCount = 1000

// outcome is what a run printed and how it ends.
type outcome struct {
	stdout, stderr string
	code           int
}

func main() {
	args := make([]string, 0, len(os.Args))
	for _, a := range os.Args[1:] {
		args = append(args, lossyUTF8(a))
	}
	o := run(args, now())
	if o.stdout != "" {
		if _, err := os.Stdout.WriteString(o.stdout); err != nil {
			os.Exit(1)
		}
	}
	if o.stderr != "" {
		fmt.Fprintln(os.Stderr, strings.TrimRight(o.stderr, " \t\n\f\r"))
	}
	os.Exit(o.code)
}

// now returns the current UTC time from the system clock, to the second.
func now() cron.Time {
	t, err := cron.TimeFromUnix(time.Now().Unix())
	if err != nil {
		return cron.Time{Year: 1970, Month: 1, Day: 1}
	}
	return t
}

// run parses the command line (without the program name) and runs it without touching the
// terminal or the clock; now stands in for an omitted --from.
func run(args []string, now cron.Time) outcome {
	inv, early := parseArgs(args)
	if early != nil {
		return *early
	}
	switch inv.cmd.name {
	case "next", "prev":
		return runs(inv, now)
	case "validate":
		return validate(inv.expr, inv.json)
	}
	return describe(inv.expr, inv.json)
}

func ok(stdout string) outcome {
	return outcome{stdout: stdout}
}

func failure(body string, message string, asJSON bool) outcome {
	if asJSON {
		return outcome{stdout: `{"error":` + body + "}\n", code: 1}
	}
	return outcome{stderr: "error: " + message + "\n", code: 1}
}

// errorBody is the JSON object for an error.
func errorBody(code, field, message, input string) string {
	return fmt.Sprintf(`{"code":%s,"field":%s,"message":%s,"input":%s}`,
		jsonString(code), jsonString(field), jsonString(message), jsonString(input))
}

func inputError(err error, input string, asJSON bool) outcome {
	e := err.(*cron.Error)
	return failure(errorBody(string(e.Code), e.Field, e.Error(), input), e.Error(), asJSON)
}

func runs(inv *invocation, now cron.Time) outcome {
	if inv.count == 0 || inv.count > maxCount {
		return outcome{stderr: fmt.Sprintf("error: --count must be from 1 to %d\n\nFor more information, try '--help'.\n", maxCount), code: 2}
	}
	s, err := cron.Parse(inv.expr)
	if err != nil {
		return inputError(err, inv.expr, inv.json)
	}
	start := now
	if inv.from != nil {
		if start, err = cron.ParseTime(*inv.from); err != nil {
			return inputError(err, *inv.from, inv.json)
		}
	}
	forward := inv.cmd.name == "next"
	var found []string
	for at := start; len(found) < int(inv.count); {
		var t cron.Time
		var more bool
		if forward {
			t, more = s.NextAfter(at)
		} else {
			t, more = s.PreviousBefore(at)
		}
		if !more {
			break
		}
		found = append(found, t.Format())
		at = t
	}
	if len(found) == 0 {
		direction := "before"
		if forward {
			direction = "after"
		}
		message := fmt.Sprintf("\"%s\" has no run within %d years %s %s", inv.expr, cron.SearchYears, direction, start.Format())
		return failure(errorBody("no_runs", "", message, inv.expr), message, inv.json)
	}
	if inv.json {
		quoted := make([]string, len(found))
		for i, f := range found {
			quoted[i] = jsonString(f)
		}
		return ok(fmt.Sprintf(`{"expression":%s,"fields":%s,"from":%s,"runs":[%s]}`+"\n",
			jsonString(s.Source), jsonString(s.Fields), jsonString(start.Format()), strings.Join(quoted, ",")))
	}
	return ok(strings.Join(found, "\n") + "\n")
}

func validate(expr string, asJSON bool) outcome {
	s, err := cron.Parse(expr)
	if err != nil {
		if asJSON {
			e := err.(*cron.Error)
			return outcome{stdout: `{"valid":false,"error":` + errorBody(string(e.Code), e.Field, e.Error(), expr) + "}\n", code: 1}
		}
		return inputError(err, expr, asJSON)
	}
	possible := s.IsPossible()
	if asJSON {
		return ok(fmt.Sprintf(`{"valid":true,"expression":%s,"fields":%s,"has_seconds":%t,"possible":%t,"description":%s}`+"\n",
			jsonString(s.Source), jsonString(s.Fields), s.HasSeconds, possible, jsonString(s.Describe())))
	}
	note := ""
	if !possible {
		note = "\nnote: it never runs, since no date matches"
	}
	return ok("valid: " + s.Fields + "\n" + s.Describe() + note + "\n")
}

func describe(expr string, asJSON bool) outcome {
	s, err := cron.Parse(expr)
	if err != nil {
		return inputError(err, expr, asJSON)
	}
	if asJSON {
		return ok(fmt.Sprintf(`{"expression":%s,"fields":%s,"description":%s}`+"\n",
			jsonString(s.Source), jsonString(s.Fields), jsonString(s.Describe())))
	}
	return ok(s.Describe() + "\n")
}

// jsonString writes s as a JSON string the way Blood's encoder does: it escapes quotes,
// backslashes and control characters, and leaves everything else as is (including <, > and &,
// and U+2028 and U+2029, which encoding/json would escape).
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// lossyUTF8 replaces each maximal invalid byte sequence in s with U+FFFD, as Blood does when it
// reads the command line (the WHATWG and Unicode "maximal subpart" rule).
func lossyUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += maximalSubpart(s[i:])
	}
	return b.String()
}

// maximalSubpart returns the length of the invalid sequence starting s: the lead byte plus any
// continuation bytes that could still have completed it.
func maximalSubpart(s string) int {
	c := s[0]
	need, lo, hi := 0, byte(0x80), byte(0xBF)
	switch {
	case c >= 0xC2 && c <= 0xDF:
		need = 1
	case c == 0xE0:
		need, lo = 2, 0xA0
	case c == 0xED:
		need, hi = 2, 0x9F
	case c >= 0xE1 && c <= 0xEF:
		need = 2
	case c == 0xF0:
		need, lo = 3, 0x90
	case c == 0xF4:
		need, hi = 3, 0x8F
	case c >= 0xF1 && c <= 0xF3:
		need = 3
	}
	n := 1
	for n <= need && n < len(s) {
		b := s[n]
		if n == 1 && (b < lo || b > hi) || n > 1 && (b < 0x80 || b > 0xBF) {
			break
		}
		n++
	}
	return n
}
