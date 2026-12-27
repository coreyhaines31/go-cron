// Package cron parses cron expressions such as "*/15 9-17 * * MON-FRI", checks them, lists the
// next (or previous) run times after a given time, and describes them in plain English.
//
// It is a library, not a job runner: it never schedules, waits for or executes anything. Times
// have no time zone (see [Time]).
package cron

import "strings"

// Schedule is a parsed cron expression. Source is the expression as given (trimmed) and Fields
// the fields it stands for, with shortcuts expanded and single spaces, such as "0 0 * * *" for
// @daily. A 5-field expression has HasSeconds false and a Second field of 0.
//
// Days follow Vixie cron: when both DayOfMonth and DayOfWeek are restricted, a day matches if
// either one matches. A field counts as unrestricted when its text starts with * (so */2 in day
// of month still means "and"), as in Vixie cron.
type Schedule struct {
	Source     string
	Fields     string
	HasSeconds bool
	Second     Field
	Minute     Field
	Hour       Field
	DayOfMonth Field
	Month      Field
	DayOfWeek  Field
}

var shortcuts = [...][2]string{
	{"@yearly", "0 0 1 1 *"},
	{"@annually", "0 0 1 1 *"},
	{"@monthly", "0 0 1 * *"},
	{"@weekly", "0 0 * * 0"},
	{"@daily", "0 0 * * *"},
	{"@midnight", "0 0 * * *"},
	{"@hourly", "0 * * * *"},
}

// Shortcut returns the fields a shortcut stands for, such as "0 0 * * *" for @daily, or "" when
// name is not a shortcut. Case and surrounding spaces are ignored.
func Shortcut(name string) string {
	n := trimSpace(name)
	for _, row := range shortcuts {
		if equalFoldASCII(n, row[0]) {
			return row[1]
		}
	}
	return ""
}

// Parse parses a cron expression: 5 fields (minute, hour, day of month, month, day of week), 6
// fields with seconds first, or a shortcut such as @daily. Fields take *, numbers, lists
// (1,2,3), ranges (1-5), steps (*/15, 1-10/2, 5/15), month names JAN-DEC and day names SUN-SAT
// (any case). Day of week takes 0-7, where both 0 and 7 are Sunday. Errors are [*Error] values.
func Parse(input string) (*Schedule, error) {
	source := trimSpace(strings.ReplaceAll(input, "\t", " "))
	if source == "" {
		return nil, &Error{Code: ErrEmpty}
	}
	text := source
	if strings.HasPrefix(source, "@") {
		if text = Shortcut(source); text == "" {
			reason := "use @yearly, @annually, @monthly, @weekly, @daily, @midnight or @hourly"
			if equalFoldASCII(source, "@reboot") {
				reason = "@reboot runs at startup and has no run times"
			}
			return nil, &Error{Code: ErrUnknownShortcut, Input: source, Reason: reason}
		}
	}
	var words []string
	for _, w := range strings.Split(text, " ") {
		if w != "" {
			words = append(words, w)
		}
	}
	if len(words) != 5 && len(words) != 6 {
		return nil, &Error{Code: ErrFieldCount, Input: source, Count: len(words)}
	}
	s := &Schedule{Source: source, Fields: strings.Join(words, " "), HasSeconds: len(words) == 6}
	if !s.HasSeconds {
		words = append([]string{"0"}, words...)
	}
	targets := []*Field{&s.Second, &s.Minute, &s.Hour, &s.DayOfMonth, &s.Month, &s.DayOfWeek}
	for i, target := range targets {
		f, err := ParseField(i, words[i])
		if err != nil {
			return nil, err
		}
		*target = f
	}
	return s, nil
}

// IsValid reports whether [Parse] would succeed.
func IsValid(input string) bool {
	_, err := Parse(input)
	return err == nil
}
