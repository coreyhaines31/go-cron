package cron

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// values returns the values field index of input allows, comma-separated, or the error code.
func values(input string, index int) string {
	s, err := Parse(input)
	if err != nil {
		return "error " + string(err.(*Error).Code)
	}
	f := []Field{s.Second, s.Minute, s.Hour, s.DayOfMonth, s.Month, s.DayOfWeek}[index]
	var shown []string
	for _, v := range f.Values() {
		shown = append(shown, strconv.Itoa(v))
	}
	return strings.Join(shown, ",")
}

// refusal returns the error as "code/field: message", or "ok".
func refusal(input string) string {
	_, err := Parse(input)
	if err == nil {
		return "ok"
	}
	var e *Error
	if !errors.As(err, &e) {
		return "not a *cron.Error: " + err.Error()
	}
	return fmt.Sprintf("%s/%s: %s", e.Code, e.Field, e.Error())
}

func expanded(input string) string {
	s, err := Parse(input)
	if err != nil {
		return "error " + string(err.(*Error).Code)
	}
	return s.Fields
}

func checkValues(t *testing.T, cases []struct {
	expr  string
	index int
	want  string
}) {
	t.Helper()
	for _, c := range cases {
		if got := values(c.expr, c.index); got != c.want {
			t.Errorf("values(%q, %d) = %q, want %q", c.expr, c.index, got, c.want)
		}
	}
}

func TestSteps(t *testing.T) {
	checkValues(t, []struct {
		expr  string
		index int
		want  string
	}{
		{"*/15 * * * *", MinuteField, "0,15,30,45"},
		{"1-10/2 * * * *", MinuteField, "1,3,5,7,9"},
		{"5/20 * * * *", MinuteField, "5,25,45"},
		{"0 */7 * * *", HourField, "0,7,14,21"},
		{"0 0 */10 * *", DayOfMonthField, "1,11,21,31"},
		{"0 0 * */4 *", MonthField, "1,5,9"},
		{"0 0 * * */2", DayOfWeekField, "0,2,4,6"},
		{"*/60 * * * *", MinuteField, "0"},
	})
}

func TestRangesAndLists(t *testing.T) {
	checkValues(t, []struct {
		expr  string
		index int
		want  string
	}{
		{"1,2,3 * * * *", MinuteField, "1,2,3"},
		{"1-3,10-12 * * * *", MinuteField, "1,2,3,10,11,12"},
		{"0 22,2,9-10 * * *", HourField, "2,9,10,22"},
		{"0 0 15,1 * *", DayOfMonthField, "1,15"},
		{"59 23 31 12 *", MinuteField, "59"},
		{"0 0 1-3,2-4 * *", DayOfMonthField, "1,2,3,4"},
		{"0005 * * * *", MinuteField, "5"},
	})
}

func TestMonthAndDayNamesAnyCaseAndSevenAsSunday(t *testing.T) {
	checkValues(t, []struct {
		expr  string
		index int
		want  string
	}{
		{"0 0 1 JAN-MAR *", MonthField, "1,2,3"},
		{"0 0 1 jan,Jul,DEC *", MonthField, "1,7,12"},
		{"0 9 * * MON-FRI", DayOfWeekField, "1,2,3,4,5"},
		{"0 9 * * sun", DayOfWeekField, "0"},
		{"0 9 * * 7", DayOfWeekField, "0"},
		{"0 9 * * 5-7", DayOfWeekField, "0,5,6"},
		{"0 9 * * SAT,SUN", DayOfWeekField, "0,6"},
		{"0 9 * * 1-7", DayOfWeekField, "0,1,2,3,4,5,6"},
		{"0 0 1 FEB-4 *", MonthField, "2,3,4"},
	})
}

func TestShortcutsExpandToFiveFields(t *testing.T) {
	for in, want := range map[string]string{
		"@yearly": "0 0 1 1 *", "@annually": "0 0 1 1 *", "@monthly": "0 0 1 * *", "@weekly": "0 0 * * 0",
		"@daily": "0 0 * * *", "@MIDNIGHT": "0 0 * * *", " @hourly ": "0 * * * *",
	} {
		if got := expanded(in); got != want {
			t.Errorf("expanded(%q) = %q, want %q", in, got, want)
		}
	}
	s, err := Parse("@daily")
	if err != nil || s.Source != "@daily" || s.HasSeconds {
		t.Errorf("Parse(@daily) = %+v, %v", s, err)
	}
	if Shortcut("@reboot") != "" || Shortcut("daily") != "" || Shortcut("@Weekly") != "0 0 * * 0" {
		t.Error("Shortcut answers wrongly")
	}
}

func TestSixFieldsPutSecondsFirst(t *testing.T) {
	s, err := Parse("30 */20 * * * *")
	if err != nil || !s.HasSeconds || s.Fields != "30 */20 * * * *" {
		t.Fatalf("Parse(6 fields) = %+v, %v", s, err)
	}
	checkValues(t, []struct {
		expr  string
		index int
		want  string
	}{
		{"30 */20 * * * *", SecondField, "30"},
		{"30 */20 * * * *", MinuteField, "0,20,40"},
		{"*/20 * * * *", SecondField, "0"},
	})
	if s, _ := Parse("*/20 * * * *"); s.HasSeconds {
		t.Error("a 5-field expression has no seconds")
	}
}

func TestExtraSpacesAndTabsSeparateFields(t *testing.T) {
	if got := expanded("  0  9 * *\tMON "); got != "0 9 * * MON" {
		t.Errorf("got %q", got)
	}
	if s, _ := Parse("\f0 9 * * MON\r\n"); s == nil || s.Source != "0 9 * * MON" {
		t.Errorf("form feed, CR and LF must be trimmed: %+v", s)
	}
	// A vertical tab is not trimmed, as in Blood.
	if got := refusal("\v@daily"); !strings.HasPrefix(got, "field_count/: \"\v@daily\" has 1 field;") {
		t.Errorf("got %q", got)
	}
}

func TestAFieldStartingWithStarCountsAsUnrestricted(t *testing.T) {
	s, _ := Parse("0 0 */2 * MON")
	if !s.DayOfMonth.Star || s.DayOfWeek.Star {
		t.Errorf("stars = %v, %v", s.DayOfMonth.Star, s.DayOfWeek.Star)
	}
	if s, _ := Parse("0 0 1-31 * *"); s.DayOfMonth.Star {
		t.Error("1-31 is restricted")
	}
}

func TestWrongFieldCountsAndShortcutsAreRefused(t *testing.T) {
	empty := "empty/: empty expression: give 5 fields (minute hour day-of-month month day-of-week) or a shortcut such as @daily"
	exact := map[string]string{
		"":        empty,
		"   ":     empty,
		"@reboot": `unknown_shortcut/: unknown shortcut "@reboot": @reboot runs at startup and has no run times`,
		"* * * *": `field_count/: "* * * *" has 4 fields; expected 5 (minute hour day-of-month month day-of-week) or 6 with seconds first`,
	}
	for in, want := range exact {
		if got := refusal(in); got != want {
			t.Errorf("refusal(%q) = %q, want %q", in, got, want)
		}
	}
	prefixes := map[string]string{
		"* * * * * * *": `field_count/: "* * * * * * *" has 7 fields`,
		"*":             `field_count/: "*" has 1 field;`,
		"@often":        `unknown_shortcut/: unknown shortcut "@often": use @yearly, @annually, @monthly, @weekly, @daily, @midnight or @hourly`,
	}
	for in, want := range prefixes {
		if got := refusal(in); !strings.HasPrefix(got, want) {
			t.Errorf("refusal(%q) = %q, want prefix %q", in, got, want)
		}
	}
}

func TestOutOfRangeValuesNameTheField(t *testing.T) {
	for in, want := range map[string]string{
		"60 * * * *":                       `bad_field/minute: bad minute field "60": 60 is out of range 0-59`,
		"* 24 * * *":                       `bad_field/hour: bad hour field "24": 24 is out of range 0-23`,
		"* * 0 * *":                        `bad_field/day of month: bad day of month field "0": 0 is out of range 1-31`,
		"* * 32 * *":                       `bad_field/day of month: bad day of month field "32": 32 is out of range 1-31`,
		"* * * 13 *":                       `bad_field/month: bad month field "13": 13 is out of range 1-12`,
		"* * * 0 *":                        `bad_field/month: bad month field "0": 0 is out of range 1-12`,
		"* * * * 8":                        `bad_field/day of week: bad day of week field "8": 8 is out of range 0-7`,
		"60 * * * * *":                     `bad_field/second: bad second field "60": 60 is out of range 0-59`,
		"1,2,99999999999999999999 * * * *": `bad_field/minute: bad minute field "1,2,99999999999999999999": 99999999999999999999 is out of range 0-59`,
		"0060 * * * *":                     `bad_field/minute: bad minute field "0060": 60 is out of range 0-59`,
	} {
		if got := refusal(in); got != want {
			t.Errorf("refusal(%q) =\n  %q, want\n  %q", in, got, want)
		}
	}
}

func TestMalformedValuesRangesAndStepsAreRefused(t *testing.T) {
	for in, want := range map[string]string{
		"* * * FOO *":     `bad_field/month: bad month field "FOO": "FOO" is not a number from 1 to 12 or a name JAN-DEC`,
		"* * * * MONDAY":  `bad_field/day of week: bad day of week field "MONDAY": "MONDAY" is not a number from 0 to 7 or a name SUN-SAT`,
		"a * * * *":       `bad_field/minute: bad minute field "a": "a" is not a number from 0 to 59`,
		"* * MON * *":     `bad_field/day of month: bad day of month field "MON": "MON" is not a number from 1 to 31`,
		"* * * * MON-SUN": `bad_field/day of week: bad day of week field "MON-SUN": the range MON-SUN ends before it starts`,
		"30-10 * * * *":   `bad_field/minute: bad minute field "30-10": the range 30-10 ends before it starts`,
		"*/0 * * * *":     `bad_field/minute: bad minute field "*/0": a step of 0 is not allowed`,
		"*/61 * * * *":    `bad_field/minute: bad minute field "*/61": the step 61 is larger than the field's 60 values`,
		"*/99999 * * * *": `bad_field/minute: bad minute field "*/99999": the step 61 is larger than the field's 60 values`,
		"* * * * */8":     `bad_field/day of week: bad day of week field "*/8": the step 8 is larger than the field's 7 values`,
		"* */x * * *":     `bad_field/hour: bad hour field "*/x": the step after / must be a whole number`,
		"* */ * * *":      `bad_field/hour: bad hour field "*/": the step after / must be a whole number`,
		"* * * * 1/2/3":   `bad_field/day of week: bad day of week field "1/2/3": "1/2/3" has more than one /`,
		"1-2-3 * * * *":   `bad_field/minute: bad minute field "1-2-3": "1-2-3" has more than one -`,
		"1,,2 * * * *":    `bad_field/minute: bad minute field "1,,2": a list item is empty`,
		"1, * * * *":      `bad_field/minute: bad minute field "1,": a list item is empty`,
		"5- * * * *":      `bad_field/minute: bad minute field "5-": a value is missing`,
		"-5 * * * *":      `bad_field/minute: bad minute field "-5": a value is missing`,
		"* * L * *":       `bad_field/day of month: bad day of month field "L": L, W, # and ? are not supported in v1`,
		"* * 15W * *":     `bad_field/day of month: bad day of month field "15W": L, W, # and ? are not supported in v1`,
		"* * * * 5#3":     `bad_field/day of week: bad day of week field "5#3": L, W, # and ? are not supported in v1`,
		"* * ? * MON":     `bad_field/day of month: bad day of month field "?": L, W, # and ? are not supported in v1`,
		"* * l * *":       `bad_field/day of month: bad day of month field "l": "l" is not a number from 1 to 31`,
	} {
		if got := refusal(in); got != want {
			t.Errorf("refusal(%q) =\n  %q, want\n  %q", in, got, want)
		}
	}
	if IsValid("61 * * * *") {
		t.Error("61 minutes is valid")
	}
	if !IsValid("0 0 30 2 *") {
		t.Error("February 30 must parse (it just never runs)")
	}
}
