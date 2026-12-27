package cron

import "fmt"

// Time is a wall-clock time to the second, with no time zone: read it as UTC or as naive local
// time. Years run from [MinYear] to [MaxYear] on the proleptic Gregorian calendar. Build one with
// [NewTime] or [ParseTime] to have it checked.
type Time struct {
	Year, Month, Day     int
	Hour, Minute, Second int
}

// The years a Time can hold.
const (
	MinYear = 1
	MaxYear = 9999
)

// IsLeapYear reports whether year has a February 29 (Gregorian rules).
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

// DaysInMonth returns the number of days in month (1 to 12) of year.
func DaysInMonth(year, month int) int {
	switch month {
	case 2:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

// floorDiv divides rounding toward negative infinity.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// DaysFromCivil returns the days since 1970-01-01 for a valid civil date (Howard Hinnant's
// algorithm).
func DaysFromCivil(year, month, day int) int64 {
	y := int64(year)
	if month <= 2 {
		y--
	}
	era := floorDiv(y, 400)
	yoe := y - era*400
	m := int64(month)
	mp := m + 9
	if m > 2 {
		mp = m - 3
	}
	doy := (153*mp+2)/5 + int64(day) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// CivilFromDays returns the civil date days after 1970-01-01, at midnight.
func CivilFromDays(days int64) Time {
	z := days + 719468
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d := doy - (153*mp+2)/5 + 1
	m := mp - 9
	if mp < 10 {
		m = mp + 3
	}
	y := yoe + era*400
	if m <= 2 {
		y++
	}
	return Time{Year: int(y), Month: int(m), Day: int(d)}
}

// WeekdayOfDays returns the day of the week for a days-since-1970 count: 0 is Sunday, 6 is
// Saturday.
func WeekdayOfDays(days int64) int {
	// 1970-01-01 was a Thursday (4).
	return int((days%7 + 7 + 4) % 7)
}

// NewTime builds a time, or fails with an ErrBadTime [*Error] when a part is out of range (such
// as February 30 or hour 24).
func NewTime(year, month, day, hour, minute, second int) (Time, error) {
	input := fmt.Sprintf("%d-%d-%d %d:%d:%d", year, month, day, hour, minute, second)
	bad := func(reason string) (Time, error) {
		return Time{}, &Error{Code: ErrBadTime, Input: input, Reason: reason}
	}
	if year < MinYear || year > MaxYear {
		return bad(fmt.Sprintf("the year must be from %d to %d", MinYear, MaxYear))
	}
	if month < 1 || month > 12 {
		return bad("the month must be from 1 to 12")
	}
	if n := DaysInMonth(year, month); day < 1 || day > n {
		return bad(fmt.Sprintf("the day must be from 1 to %d in that month", n))
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || second < 0 || second > 59 {
		return bad("the time of day must be from 00:00:00 to 23:59:59")
	}
	return Time{year, month, day, hour, minute, second}, nil
}

// Days returns the days since 1970-01-01 for the date part of t.
func (t Time) Days() int64 {
	return DaysFromCivil(t.Year, t.Month, t.Day)
}

// Weekday returns the day of the week: 0 is Sunday, 6 is Saturday.
func (t Time) Weekday() int {
	return WeekdayOfDays(t.Days())
}

// SecondOfDay returns the seconds since midnight.
func (t Time) SecondOfDay() int {
	return t.Hour*3600 + t.Minute*60 + t.Second
}

// Unix returns the seconds since 1970-01-01T00:00:00, reading t as UTC.
func (t Time) Unix() int64 {
	return t.Days()*86400 + int64(t.SecondOfDay())
}

// TimeFromUnix returns the UTC time seconds after 1970-01-01T00:00:00 (negative for earlier),
// or fails outside the years 1 to 9999.
func TimeFromUnix(seconds int64) (Time, error) {
	lo := DaysFromCivil(MinYear, 1, 1) * 86400
	hi := DaysFromCivil(MaxYear, 12, 31)*86400 + 86399
	if seconds < lo || seconds > hi {
		return Time{}, &Error{Code: ErrBadTime, Input: fmt.Sprint(seconds), Reason: fmt.Sprintf("it is outside the years %d to %d", MinYear, MaxYear)}
	}
	days := floorDiv(seconds, 86400)
	return at(days, int(seconds-days*86400)), nil
}

// at returns the time secondOfDay seconds into the day days after 1970-01-01.
func at(days int64, secondOfDay int) Time {
	t := CivilFromDays(days)
	t.Hour, t.Minute, t.Second = secondOfDay/3600, secondOfDay/60%60, secondOfDay%60
	return t
}

// Compare returns -1 when t is earlier than u, +1 when it is later, and 0 when they are equal.
func (t Time) Compare(u Time) int {
	a := [6]int{t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second}
	b := [6]int{u.Year, u.Month, u.Day, u.Hour, u.Minute, u.Second}
	for i := range a {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

// Format writes t as ISO 8601 without an offset: 2026-12-26T09:00:00.
func (t Time) Format() string {
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d", t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second)
}

// String is the same as [Time.Format].
func (t Time) String() string {
	return t.Format()
}

// isSpace reports whether b is ASCII whitespace as cron trims it: space, tab, line feed, form
// feed and carriage return.
func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\f' || b == '\r'
}

// trimSpace removes leading and trailing ASCII whitespace (see isSpace).
func trimSpace(s string) string {
	for len(s) > 0 && isSpace(s[0]) {
		s = s[1:]
	}
	for len(s) > 0 && isSpace(s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return s
}

// digitsAt reads exactly width ASCII digits of s starting at at.
func digitsAt(s string, at, width int) (int, bool) {
	if at+width > len(s) {
		return 0, false
	}
	n := 0
	for _, c := range []byte(s[at : at+width]) {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// ParseTime reads YYYY-MM-DD, YYYY-MM-DDTHH:MM or YYYY-MM-DDTHH:MM:SS. A space works in place of
// T, and a trailing Z is allowed (the time is read as UTC either way). Numeric offsets such as
// +02:00 and fractional seconds are refused, since v1 has no time zones. Errors are ErrBadTime
// [*Error] values.
func ParseTime(input string) (Time, error) {
	const shape = "expected YYYY-MM-DD, YYYY-MM-DDTHH:MM or YYYY-MM-DDTHH:MM:SS"
	const zone = "time zone offsets and fractional seconds are not supported; give UTC or local wall time as YYYY-MM-DDTHH:MM:SS"
	bad := func(reason string) (Time, error) {
		return Time{}, &Error{Code: ErrBadTime, Input: input, Reason: reason}
	}
	s := trimSpace(input)
	if n := len(s); n > 0 && (s[n-1] == 'Z' || s[n-1] == 'z') {
		s = s[:n-1]
	}
	year, ok1 := digitsAt(s, 0, 4)
	month, ok2 := digitsAt(s, 5, 2)
	day, ok3 := digitsAt(s, 8, 2)
	if !ok1 || !ok2 || !ok3 || s[4] != '-' || s[7] != '-' {
		return bad(shape)
	}
	hour, minute, second := 0, 0, 0
	if len(s) > 10 {
		if sep := s[10]; sep != 'T' && sep != 't' && sep != ' ' {
			return bad(shape)
		}
		var okH, okM bool
		hour, okH = digitsAt(s, 11, 2)
		minute, okM = digitsAt(s, 14, 2)
		if !okH || !okM || s[13] != ':' {
			return bad(shape)
		}
		if len(s) > 16 {
			if s[16] != ':' {
				return bad(zone)
			}
			var okS bool
			if second, okS = digitsAt(s, 17, 2); !okS {
				return bad(shape)
			}
			if len(s) > 19 {
				return bad(zone)
			}
		}
	}
	t, err := NewTime(year, month, day, hour, minute, second)
	if err != nil {
		return bad(err.(*Error).Reason)
	}
	return t, nil
}
