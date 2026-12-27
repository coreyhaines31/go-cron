package cron

import (
	"errors"
	"testing"
)

func TestLeapYearsFollowGregorianRules(t *testing.T) {
	for year, want := range map[int]bool{2024: true, 2000: true, 1900: false, 2100: false, 2026: false} {
		if got := IsLeapYear(year); got != want {
			t.Errorf("IsLeapYear(%d) = %v, want %v", year, got, want)
		}
	}
	for _, c := range []struct{ year, month, want int }{{2024, 2, 29}, {2100, 2, 28}, {2026, 4, 30}, {2026, 12, 31}} {
		if got := DaysInMonth(c.year, c.month); got != c.want {
			t.Errorf("DaysInMonth(%d, %d) = %d, want %d", c.year, c.month, got, c.want)
		}
	}
}

func mustTime(t *testing.T, s string) Time {
	t.Helper()
	v, err := ParseTime(s)
	if err != nil {
		t.Fatalf("ParseTime(%q): %v", s, err)
	}
	return v
}

func TestCivilDayNumbersRoundTripAndKnowTheWeekday(t *testing.T) {
	if got := DaysFromCivil(1970, 1, 1); got != 0 {
		t.Errorf("DaysFromCivil(1970-01-01) = %d", got)
	}
	if got := DaysFromCivil(2000, 3, 1); got != 11017 {
		t.Errorf("DaysFromCivil(2000-03-01) = %d", got)
	}
	if got := DaysFromCivil(1969, 12, 31); got != -1 {
		t.Errorf("DaysFromCivil(1969-12-31) = %d", got)
	}
	for days, want := range map[int64]string{
		11017:                       "2000-03-01T00:00:00",
		-719162:                     "0001-01-01T00:00:00",
		DaysFromCivil(9999, 12, 31): "9999-12-31T00:00:00",
	} {
		if got := CivilFromDays(days).Format(); got != want {
			t.Errorf("CivilFromDays(%d) = %s, want %s", days, got, want)
		}
	}
	// 2026-12-26 is a Saturday, 2024-02-29 a Thursday, 0001-01-01 a Monday.
	for s, want := range map[string]int{"2026-12-26": 6, "2024-02-29": 4, "0001-01-01": 1} {
		if got := mustTime(t, s).Weekday(); got != want {
			t.Errorf("%s weekday = %d, want %d", s, got, want)
		}
	}
	for d := int64(0); d < 1600; d++ {
		day := (d - 800) * 97
		if got := CivilFromDays(day).Days(); got != day {
			t.Fatalf("CivilFromDays(%d).Days() = %d", day, got)
		}
	}
}

func TestParseTimeReadsISOTimesWithoutOffsets(t *testing.T) {
	for in, want := range map[string]string{
		"2026-12-26T08:00:00":  "2026-12-26T08:00:00",
		"2026-12-26T08:00":     "2026-12-26T08:00:00",
		"2026-12-26 08:05:09":  "2026-12-26T08:05:09",
		"2026-12-26":           "2026-12-26T00:00:00",
		"2026-12-26T23:59:59Z": "2026-12-26T23:59:59",
		" 2024-02-29T12:00 ":   "2024-02-29T12:00:00",
		"2026-12-26t08:00z":    "2026-12-26T08:00:00",
	} {
		if got := mustTime(t, in).Format(); got != want {
			t.Errorf("ParseTime(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestParseTimeRefusesMalformedAndImpossibleTimes(t *testing.T) {
	const shape = "expected YYYY-MM-DD, YYYY-MM-DDTHH:MM or YYYY-MM-DDTHH:MM:SS"
	const zone = "time zone offsets and fractional seconds are not supported; give UTC or local wall time as YYYY-MM-DDTHH:MM:SS"
	for in, reason := range map[string]string{
		"":                          shape,
		"2026-13-01":                "the month must be from 1 to 12",
		"2026-02-29":                "the day must be from 1 to 28 in that month",
		"2026-04-31":                "the day must be from 1 to 30 in that month",
		"2026-12-26T24:00":          "the time of day must be from 00:00:00 to 23:59:59",
		"2026-12-26T12:60":          "the time of day must be from 00:00:00 to 23:59:59",
		"2026-12-26T12:00:00+02:00": zone,
		"2026-12-26T09:00+01:00":    zone,
		"2026-12-26T12:00:00.5":     zone,
		"2026/12/26":                shape,
		"26-12-2026":                shape,
		"0000-01-01":                "the year must be from 1 to 9999",
		"2026-12-26T8:00":           shape,
		"2026-12-26T08:00:0":        shape,
		"2026-12-26X08:00":          shape,
	} {
		_, err := ParseTime(in)
		var e *Error
		if !errors.As(err, &e) || e.Code != ErrBadTime || e.Input != in || e.Reason != reason {
			t.Errorf("ParseTime(%q) error = %#v, want bad_time %q", in, err, reason)
		}
	}
	if _, err := NewTime(2026, 2, 30, 0, 0, 0); err == nil || err.Error() != `bad time "2026-2-30 0:0:0": the day must be from 1 to 28 in that month` {
		t.Errorf("NewTime(2026-02-30) error = %v", err)
	}
}

func TestUnixSecondsConvertBothWaysAsUTC(t *testing.T) {
	if got := mustTime(t, "2026-12-26T08:00:00").Unix(); got != 1798272000 {
		t.Errorf("Unix() = %d", got)
	}
	for secs, want := range map[int64]string{1798272000: "2026-12-26T08:00:00", -1: "1969-12-31T23:59:59", 0: "1970-01-01T00:00:00"} {
		got, err := TimeFromUnix(secs)
		if err != nil || got.Format() != want {
			t.Errorf("TimeFromUnix(%d) = %v, %v; want %s", secs, got, err, want)
		}
	}
	if _, err := TimeFromUnix(253402300800); err == nil {
		t.Error("TimeFromUnix(253402300800) succeeded past year 9999")
	}
}

func TestTimeCompareOrdersFieldByField(t *testing.T) {
	a, b := mustTime(t, "2026-12-26T08:00:00"), mustTime(t, "2026-12-26T08:00:01")
	if a.Compare(b) != -1 || b.Compare(a) != 1 || a.Compare(a) != 0 {
		t.Errorf("Compare is wrong for %v and %v", a, b)
	}
	if mustTime(t, "2025-12-31T23:59:59").Compare(mustTime(t, "2026-01-01")) != -1 {
		t.Error("an earlier year must compare earlier regardless of later fields")
	}
}
