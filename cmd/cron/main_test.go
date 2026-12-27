package main

import (
	"strings"
	"testing"

	cron "github.com/coreyhaines31/go-cron"
)

// cronCLI runs the command line with the clock fixed at 2026-12-26T08:00:00.
func cronCLI(args ...string) outcome {
	return run(args, cron.Time{Year: 2026, Month: 12, Day: 26, Hour: 8})
}

func check(t *testing.T, o outcome, code int, stdout, stderr string) {
	t.Helper()
	if o.code != code || o.stdout != stdout || o.stderr != stderr {
		t.Errorf("got code %d\nstdout %q\nstderr %q\nwant code %d\nstdout %q\nstderr %q", o.code, o.stdout, o.stderr, code, stdout, stderr)
	}
}

func TestNextListsRunTimesOnePerLine(t *testing.T) {
	check(t, cronCLI("next", "*/15 9-17 * * MON-FRI", "--from", "2026-12-26T08:00:00", "--count", "5"), 0,
		"2026-12-28T09:00:00\n2026-12-28T09:15:00\n2026-12-28T09:30:00\n2026-12-28T09:45:00\n2026-12-28T10:00:00\n", "")
}

func TestNextStartsFromNowAndListsFiveByDefault(t *testing.T) {
	o := cronCLI("next", "@daily")
	if lines := strings.Count(o.stdout, "\n"); lines != 5 || !strings.HasPrefix(o.stdout, "2026-12-27T00:00:00\n") {
		t.Errorf("got %q", o.stdout)
	}
}

func TestNextJSON(t *testing.T) {
	check(t, cronCLI("next", "@weekly", "--count", "2", "--json"), 0,
		`{"expression":"@weekly","fields":"0 0 * * 0","from":"2026-12-26T08:00:00","runs":["2026-12-27T00:00:00","2027-01-03T00:00:00"]}`+"\n", "")
}

func TestPrevListsEarlierRunsLatestFirst(t *testing.T) {
	check(t, cronCLI("prev", "0 0 1 * *", "--from", "2026-12-26T08:00:00", "--count", "2"), 0,
		"2026-12-01T00:00:00\n2026-11-01T00:00:00\n", "")
	check(t, cronCLI("prev", "@hourly"), 0, "2026-12-26T07:00:00\n", "")
}

func TestValidateShowsTheExpansionAndDescription(t *testing.T) {
	check(t, cronCLI("validate", "0 0 1 * *"), 0, "valid: 0 0 1 * *\nAt 00:00 on day 1 of the month\n", "")
	check(t, cronCLI("validate", "@hourly", "--json"), 0,
		`{"valid":true,"expression":"@hourly","fields":"0 * * * *","has_seconds":false,"possible":true,"description":"Every hour"}`+"\n", "")
	check(t, cronCLI("validate", "0 0 30 2 *"), 0,
		"valid: 0 0 30 2 *\nAt 00:00 on February 30 (never runs: no such date)\nnote: it never runs, since no date matches\n", "")
	check(t, cronCLI("validate", "30 */20 * * * *", "--json"), 0,
		`{"valid":true,"expression":"30 */20 * * * *","fields":"30 */20 * * * *","has_seconds":true,"possible":true,"description":"At second 30, every 20 minutes"}`+"\n", "")
}

func TestDescribePrintsPlainEnglish(t *testing.T) {
	check(t, cronCLI("describe", "@daily"), 0, "At 00:00\n", "")
	check(t, cronCLI("describe", "0 9 * * MON", "--json"), 0,
		`{"expression":"0 9 * * MON","fields":"0 9 * * MON","description":"At 09:00 on Monday"}`+"\n", "")
}

func TestInvalidExpressionsExitOneAndNameTheField(t *testing.T) {
	check(t, cronCLI("validate", "0 25 * * *"), 1, "", "error: bad hour field \"25\": 25 is out of range 0-23\n")
	check(t, cronCLI("validate", "0 25 * * *", "--json"), 1,
		`{"valid":false,"error":{"code":"bad_field","field":"hour","message":"bad hour field \"25\": 25 is out of range 0-23","input":"0 25 * * *"}}`+"\n", "")
	if o := cronCLI("next", "* * * *"); o.code != 1 {
		t.Errorf("next with 4 fields exited %d", o.code)
	}
	if o := cronCLI("describe", "@reboot"); o.code != 1 {
		t.Errorf("describe @reboot exited %d", o.code)
	}
	o := cronCLI("describe", "* * * * 9", "--json")
	if o.code != 1 || !strings.HasPrefix(o.stdout, `{"error":{"code":"bad_field","field":"day of week",`) {
		t.Errorf("got %d %q", o.code, o.stdout)
	}
	// The input in JSON is the expression as given, before trimming.
	check(t, cronCLI("describe", " @often", "--json"), 1,
		`{"error":{"code":"unknown_shortcut","field":"","message":"unknown shortcut \"@often\": use @yearly, @annually, @monthly, @weekly, @daily, @midnight or @hourly","input":" @often"}}`+"\n", "")
}

func TestBadTimesExitOne(t *testing.T) {
	check(t, cronCLI("next", "@daily", "--from", "2026-02-30"), 1, "", "error: bad time \"2026-02-30\": the day must be from 1 to 28 in that month\n")
	if o := cronCLI("prev", "@daily", "--from", "2026-12-26T09:00+01:00"); o.code != 1 {
		t.Errorf("an offset exited %d", o.code)
	}
	// An invalid expression is reported before an invalid time.
	check(t, cronCLI("next", "0 25 * * *", "--from", "bad"), 1, "", "error: bad hour field \"25\": 25 is out of range 0-23\n")
	check(t, cronCLI("next", "@daily", "--from", "bad", "--json"), 1,
		`{"error":{"code":"bad_time","field":"","message":"bad time \"bad\": expected YYYY-MM-DD, YYYY-MM-DDTHH:MM or YYYY-MM-DDTHH:MM:SS","input":"bad"}}`+"\n", "")
}

func TestNoRunFoundExitsOne(t *testing.T) {
	check(t, cronCLI("next", "0 0 30 2 *", "--from", "2026-01-01"), 1, "", "error: \"0 0 30 2 *\" has no run within 400 years after 2026-01-01T00:00:00\n")
	check(t, cronCLI("prev", "0 0 31 4 *", "--json"), 1,
		`{"error":{"code":"no_runs","field":"","message":"\"0 0 31 4 *\" has no run within 400 years before 2026-12-26T08:00:00","input":"0 0 31 4 *"}}`+"\n", "")
}

const nextUsage = "\n\nUsage: cron next [OPTIONS] <EXPR>\n\nFor more information, try '--help'.\n"
const topUsageTail = "\n\nUsage: cron <COMMAND>\n\nFor more information, try '--help'.\n"

func TestUsageErrorsExitTwo(t *testing.T) {
	countRange := "error: --count must be from 1 to 1000\n\nFor more information, try '--help'.\n"
	check(t, cronCLI("next", "@daily", "--count", "0"), 2, "", countRange)
	check(t, cronCLI("next", "@daily", "--count", "1001", "--json"), 2, "", countRange)
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "error: 'cron' requires a subcommand but one was not provided" + topUsageTail},
		{[]string{"frobnicate"}, "error: unrecognized subcommand 'frobnicate'" + topUsageTail},
		{[]string{"nxt"}, "error: unrecognized subcommand 'nxt'\n\n  tip: a similar subcommand exists: 'next'" + topUsageTail},
		{[]string{"valid"}, "error: unrecognized subcommand 'valid'" + topUsageTail},
		{[]string{"--json"}, "error: unexpected argument '--json' found" + topUsageTail},
		{[]string{"--", "next"}, "error: unexpected argument 'next' found" + topUsageTail},
		{[]string{"next"}, "error: the following required arguments were not provided:\n  <EXPR>" + nextUsage},
		{[]string{"next", "--count", "x"}, "error: the following required arguments were not provided:\n  <EXPR>" + nextUsage},
		{[]string{"next", "@daily", "--count", "x"}, "error: invalid value 'x' for '--count <COUNT>': expected a number" + nextUsage},
		{[]string{"next", "@daily", "--count", "99999999999999999999x"}, "error: invalid value '99999999999999999999x' for '--count <COUNT>': expected a number at most 18446744073709551615" + nextUsage},
		{[]string{"next", "@daily", "--count"}, "error: a value is required for '--count <COUNT>' but none was supplied" + nextUsage},
		{[]string{"next", "@daily", "--count", "1", "--count"}, "error: a value is required for '--count <COUNT>' but none was supplied" + nextUsage},
		{[]string{"next", "@daily", "--from", "a", "--from", "b"}, "error: the argument '--from <TIME>' cannot be used multiple times" + nextUsage},
		{[]string{"next", "@daily", "extra"}, "error: unexpected argument 'extra' found" + nextUsage},
		{[]string{"next", "@daily", "--bogus=1"}, "error: unexpected argument '--bogus' found\n\n  tip: to pass '--bogus' as a value, use '-- --bogus'" + nextUsage},
		{[]string{"next", "@daily", "--jsn"}, "error: unexpected argument '--jsn' found\n\n  tip: a similar argument exists: '--json'" + nextUsage},
		{[]string{"next", "---json"}, "error: unexpected argument '---json' found\n\n  tip: a similar argument exists: '--json'" + nextUsage},
		{[]string{"next", "-5 * * * *"}, "error: unexpected argument '-5' found\n\n  tip: to pass '-5' as a value, use '-- -5'" + nextUsage},
		{[]string{"next", "@daily", "--json=true"}, "error: unexpected value 'true' for '--json' found; no more were expected" + nextUsage},
		{[]string{"next", "@daily", "-hx"}, "error: unexpected argument '-x' found\n\n  tip: to pass '-x' as a value, use '-- -x'" + nextUsage},
	} {
		check(t, cronCLI(c.args...), 2, "", c.want)
	}
}

func TestOptionsCanComeAnywhere(t *testing.T) {
	want := "2026-01-02T00:00:00\n2026-01-03T00:00:00\n"
	check(t, cronCLI("next", "--from", "2026-01-01", "--count", "2", "@daily"), 0, want, "")
	check(t, cronCLI("next", "@daily", "--count=+2", "--from=2026-01-01"), 0, want, "")
	// After "--", a leading dash is part of EXPR rather than an option.
	check(t, cronCLI("next", "--", "-5 * * * *"), 1, "", "error: bad minute field \"-5\": a value is missing\n")
}

func TestHelpAndVersion(t *testing.T) {
	check(t, cronCLI("--version"), 0, "0.1.0\n", "")
	check(t, cronCLI("next", "-V"), 0, "0.1.0\n", "")
	check(t, cronCLI("-hV"), 0, topHelp, "")
	if o := cronCLI("--help"); o.code != 0 || !strings.Contains(o.stdout, "Usage: cron <COMMAND>") {
		t.Errorf("got %+v", o)
	}
	// Help stops reading at once, before a later error or an invalid --count.
	check(t, cronCLI("next", "--help", "a", "b"), 0, commands[0].help, "")
	check(t, cronCLI("next", "@daily", "--count", "x", "--help"), 0, commands[0].help, "")
	if o := cronCLI("next", "--help"); !strings.Contains(o.stdout, "--json") {
		t.Errorf("next help lacks --json: %q", o.stdout)
	}
}

func TestJSONStringEscapesLikeBlood(t *testing.T) {
	got := jsonString("<&>\u2028é\x01\x1f\x7f\"\\/\t\b\f\n\r")
	want := `"<&>` + "\u2028é" + `\u0001\u001f` + "\x7f" + `\"\\/\t\b\f\n\r"`
	if got != want {
		t.Errorf("jsonString = %q, want %q", got, want)
	}
}

func TestLossyUTF8ReplacesMaximalSubparts(t *testing.T) {
	for in, want := range map[string]string{
		"ok é":           "ok é",
		"\xff\xfe a":     "�� a",
		"\xe2\x82 a":     "� a",
		"\xf0\x9f\x98 a": "� a",
		"\xed\xa0\x80":   "���",
		"a\xc3":          "a�",
		"�":              "�",
	} {
		if got := lossyUTF8(in); got != want {
			t.Errorf("lossyUTF8(%q) = %q, want %q", in, got, want)
		}
	}
}
