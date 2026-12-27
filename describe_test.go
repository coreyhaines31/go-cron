package cron

import "testing"

func said(input string) string {
	s, err := Parse(input)
	if err != nil {
		return "error " + string(err.(*Error).Code)
	}
	return s.Describe()
}

func TestDescribe(t *testing.T) {
	for in, want := range map[string]string{
		// Fixed times and weekdays.
		"0 9 * * MON":     "At 09:00 on Monday",
		"30 17 * * 1,3,5": "At 17:30 on Monday, Wednesday and Friday",
		"0 9,17 * * *":    "At 09:00 and 17:00",
		"15 0 9 * * *":    "At 09:00:15",
		"0 22 * * 1-5":    "At 22:00, Monday through Friday",
		"0 9 * * 7":       "At 09:00 on Sunday",
		// Shortcuts.
		"@yearly":   "At 00:00 on January 1",
		"@monthly":  "At 00:00 on day 1 of the month",
		"@weekly":   "At 00:00 on Sunday",
		"@daily":    "At 00:00",
		"@midnight": "At 00:00",
		"@hourly":   "Every hour",
		// Repeating times.
		"* * * * *":             "Every minute",
		"*/15 9-17 * * MON-FRI": "Every 15 minutes, between 09:00 and 17:59, Monday through Friday",
		"5 * * * *":             "At 5 minutes past the hour",
		"1 */2 * * *":           "At 1 minute past the hour, every 2 hours",
		"0 */6 * * *":           "Every 6 hours",
		"*/10 9 * * *":          "Every 10 minutes, between 09:00 and 09:59",
		"30 9-17 * * *":         "At 30 minutes past the hour, between 09:00 and 17:59",
		"0-10 * * * *":          "Every minute from 0 through 10",
		"0,30 8,12 * * *":       "At minutes 0 and 30, during hours 08 and 12",
		"*/20 * * * * *":        "Every 20 seconds",
		"10 * * * * *":          "At 10 seconds past the minute",
		"0,30 */5 * * * *":      "At seconds 0 and 30, every 5 minutes",
		"* * * * * *":           "Every second",
		"1-5,*/20 * * * *":      "At minutes 1-5,*/20",
		"0 0-12/3 * * *":        "At 0 minutes past the hour, every 3 hours from 0 through 12",
		// Days of the month and months.
		"0 0 1,15 * *":              "At 00:00 on days 1 and 15 of the month",
		"0 0 1-7 * *":               "At 00:00 on days 1 through 7 of the month",
		"0 0 */2 * *":               "At 00:00 on every 2nd day of the month",
		"0 0 1 */3 *":               "At 00:00 on day 1 of the month in every 3rd month",
		"0 12 * JAN-MAR *":          "At 12:00, January through March",
		"0 12 * 1,7 SAT,SUN":        "At 12:00 on Saturday and Sunday in January and July",
		"0 0 1-10/3 * *":            "At 00:00 on every 3rd day from day 1 through 10 of the month",
		"0 0 * 1-6/2 *":             "At 00:00 in January, March and May",
		"0 0 * * 1-5/2":             "At 00:00 on Monday, Wednesday or Friday",
		"0 0 11,12,13,21,22,23 * *": "At 00:00 on days 11, 12, 13, 21, 22 and 23 of the month",
		// Both day fields restricted read as either.
		"0 0 13 * FRI":  "At 00:00 on day 13 of the month or on Friday",
		"0 0 */2 * MON": "At 00:00 on every 2nd day of the month if it is Monday",
		// Impossible dates say they never run.
		"0 0 30 2 *": "At 00:00 on February 30 (never runs: no such date)",
	} {
		if got := said(in); got != want {
			t.Errorf("said(%q) =\n  %q, want\n  %q", in, got, want)
		}
	}
}

func TestOrdinals(t *testing.T) {
	for n, want := range map[int]string{1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th", 21: "21st", 22: "22nd", 23: "23rd", 111: "111th"} {
		if got := ordinal(n); got != want {
			t.Errorf("ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}
