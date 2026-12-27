package cron

import (
	"strings"
	"testing"
)

// Expected times below come from a separate brute-force reference, not from this code.

// next returns the next count runs after from, comma-separated.
func next(t *testing.T, expr, from string, count int) string {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	var shown []string
	for _, r := range s.NextRuns(mustTime(t, from), count) {
		shown = append(shown, r.Format())
	}
	return strings.Join(shown, ",")
}

func previous(t *testing.T, expr, before string) string {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	p, ok := s.PreviousBefore(mustTime(t, before))
	if !ok {
		return "none"
	}
	return p.Format()
}

type runCase struct {
	expr, from string
	count      int
	want       string
}

func checkNext(t *testing.T, cases []runCase) {
	t.Helper()
	for _, c := range cases {
		if got := next(t, c.expr, c.from, c.count); got != c.want {
			t.Errorf("next(%q, %s, %d) =\n  %s, want\n  %s", c.expr, c.from, c.count, got, c.want)
		}
	}
}

func checkPrevious(t *testing.T, cases [][3]string) {
	t.Helper()
	for _, c := range cases {
		if got := previous(t, c[0], c[1]); got != c[2] {
			t.Errorf("previous(%q, %s) = %s, want %s", c[0], c[1], got, c[2])
		}
	}
}

func TestStepsAndRangesOnWeekdays(t *testing.T) {
	checkNext(t, []runCase{{"*/15 9-17 * * MON-FRI", "2026-12-26T08:00:00", 5, "2026-12-28T09:00:00,2026-12-28T09:15:00,2026-12-28T09:30:00,2026-12-28T09:45:00,2026-12-28T10:00:00"}})
	checkPrevious(t, [][3]string{{"*/15 9-17 * * MON-FRI", "2026-12-28T09:00:00", "2026-12-25T17:45:00"}})
}

func TestRunsAreStrictlyAfterTheStart(t *testing.T) {
	checkNext(t, []runCase{
		{"0 9 * * *", "2026-12-26T09:00:00", 1, "2026-12-27T09:00:00"},
		{"0 9 * * *", "2026-12-26T08:59:59", 1, "2026-12-26T09:00:00"},
		{"* * * * *", "2026-12-26T08:00:30", 2, "2026-12-26T08:01:00,2026-12-26T08:02:00"},
	})
	checkPrevious(t, [][3]string{
		{"0 0 * * *", "2026-12-26T00:00:00", "2026-12-25T00:00:00"},
		{"0 0 * * *", "2026-12-26T00:00:01", "2026-12-26T00:00:00"},
	})
}

func TestMonthAndYearRollover(t *testing.T) {
	checkNext(t, []runCase{
		{"0 0 1 * *", "2026-01-31T12:00:00", 3, "2026-02-01T00:00:00,2026-03-01T00:00:00,2026-04-01T00:00:00"},
		{"0 0 1 1 *", "2026-06-01T00:00:00", 2, "2027-01-01T00:00:00,2028-01-01T00:00:00"},
		{"59 23 31 12 *", "2026-12-31T23:59:00", 1, "2027-12-31T23:59:00"},
		{"0 0 * * *", "2026-12-31T23:59:59", 1, "2027-01-01T00:00:00"},
		{"0 0 31 * *", "2026-01-31T00:00:00", 3, "2026-03-31T00:00:00,2026-05-31T00:00:00,2026-07-31T00:00:00"},
		{"0 12 * JAN-MAR SAT,SUN", "2026-12-26T08:00:00", 3, "2027-01-02T12:00:00,2027-01-03T12:00:00,2027-01-09T12:00:00"},
	})
	checkPrevious(t, [][3]string{
		{"0 0 1 1 *", "2026-01-01T00:00:00", "2025-01-01T00:00:00"},
		{"0 0 * 11 *", "2026-01-15T00:00:00", "2025-11-30T00:00:00"},
	})
}

func TestLeapDays(t *testing.T) {
	checkNext(t, []runCase{
		{"0 0 29 2 *", "2026-01-01T00:00:00", 3, "2028-02-29T00:00:00,2032-02-29T00:00:00,2036-02-29T00:00:00"},
		// 2100 is not a leap year.
		{"0 0 29 2 *", "2096-03-01T00:00:00", 1, "2104-02-29T00:00:00"},
		{"0 0 * 2 *", "2024-02-28T00:00:00", 2, "2024-02-29T00:00:00,2025-02-01T00:00:00"},
	})
	checkPrevious(t, [][3]string{{"0 0 29 2 *", "2026-01-01T00:00:00", "2024-02-29T00:00:00"}})
}

func TestDayOfMonthOrDayOfWeekWhenBothAreRestricted(t *testing.T) {
	checkNext(t, []runCase{
		// The 13th or any Friday.
		{"0 0 13 * FRI", "2026-02-01T00:00:00", 6, "2026-02-06T00:00:00,2026-02-13T00:00:00,2026-02-20T00:00:00,2026-02-27T00:00:00,2026-03-06T00:00:00,2026-03-13T00:00:00"},
		{"30 4 1,15 * 5", "2026-12-26T08:00:00", 5, "2027-01-01T04:30:00,2027-01-08T04:30:00,2027-01-15T04:30:00,2027-01-22T04:30:00,2027-01-29T04:30:00"},
		// Only one restricted: the other is ignored.
		{"0 0 13 * *", "2026-02-01T00:00:00", 2, "2026-02-13T00:00:00,2026-03-13T00:00:00"},
		{"0 0 * * FRI", "2026-02-01T00:00:00", 2, "2026-02-06T00:00:00,2026-02-13T00:00:00"},
		// A day field starting with * counts as unrestricted, so both must match: odd days that are Mondays.
		{"0 0 */2 * MON", "2026-01-01T00:00:00", 4, "2026-01-05T00:00:00,2026-01-19T00:00:00,2026-02-09T00:00:00,2026-02-23T00:00:00"},
	})
	s, _ := Parse("0 0 13 * FRI")
	if !s.DayMatches(2, 13, 5) || !s.DayMatches(2, 6, 5) || !s.DayMatches(2, 13, 2) || s.DayMatches(2, 14, 6) {
		t.Error("DayMatches does not follow the either-match rule")
	}
}

func TestSundayIsZeroOrSevenAndWeeklyRunsOnSunday(t *testing.T) {
	checkNext(t, []runCase{
		{"0 9 * * 7", "2026-12-26T08:00:00", 1, "2026-12-27T09:00:00"},
		{"@weekly", "2026-12-26T08:00:00", 1, "2026-12-27T00:00:00"},
	})
}

func TestSecondsField(t *testing.T) {
	checkNext(t, []runCase{{"*/20 * * * * *", "2026-12-26T08:00:59", 2, "2026-12-26T08:01:00,2026-12-26T08:01:20"}})
	checkPrevious(t, [][3]string{{"15 0 9 * * *", "2026-12-26T09:00:15", "2026-12-25T09:00:15"}})
}

func TestImpossibleDatesReturnNoRunsWithinTheBoundedSearch(t *testing.T) {
	checkNext(t, []runCase{
		{"0 0 30 2 *", "2026-01-01T00:00:00", 5, ""},
		{"0 0 31 4,6,9,11 *", "2026-01-01T00:00:00", 1, ""},
		// Either-match makes February 30 reachable through the weekday.
		{"0 0 30 2 MON", "2026-01-01T00:00:00", 1, "2026-02-02T00:00:00"},
	})
	checkPrevious(t, [][3]string{{"0 0 30 2 *", "2026-01-01T00:00:00", "none"}})
	for expr, want := range map[string]bool{"0 0 30 2 *": false, "0 0 31 FEB *": false, "0 0 29 2 *": true} {
		s, _ := Parse(expr)
		if got := s.IsPossible(); got != want {
			t.Errorf("IsPossible(%q) = %v, want %v", expr, got, want)
		}
	}
}

func TestTheSearchStopsAtTheEndsOfTheCalendar(t *testing.T) {
	checkNext(t, []runCase{{"* * * * *", "9999-12-31T23:58:00", 5, "9999-12-31T23:59:00"}})
	checkNext(t, []runCase{
		{"* * * * * *", "9999-12-31T23:59:59", 1, ""},
		// The next leap day would be in 10000.
		{"0 0 29 2 *", "9996-03-01T00:00:00", 1, ""},
	})
	checkPrevious(t, [][3]string{
		{"* * * * *", "0001-01-01T00:00:00", "none"},
		{"* * * * *", "0001-01-01T00:01:00", "0001-01-01T00:00:00"},
	})
}

func TestMatchesChecksEveryField(t *testing.T) {
	s, _ := Parse("0 9 * * MON")
	if !s.Matches(mustTime(t, "2026-12-28T09:00:00")) || s.Matches(mustTime(t, "2026-12-28T09:00:30")) || s.Matches(mustTime(t, "2026-12-29T09:00:00")) {
		t.Error("Matches is wrong")
	}
}

func TestNextAndPreviousAgreeWithAMinuteByMinuteScan(t *testing.T) {
	for _, expr := range []string{"*/7 */5 * * *", "0 0 13 * FRI", "15 10 */3 * 1-3", "0,30 8-9 1-7 * MON", "5 4 * 2 SUN", "0 0 L * *"} {
		s, err := Parse(expr)
		if err != nil {
			if expr != "0 0 L * *" {
				t.Errorf("Parse(%q): %v", expr, err)
			}
			continue
		}
		start := mustTime(t, "2027-12-20T00:00:00").Unix()
		var found []int64
		for i := int64(0); i < 60*24*80; i++ {
			tm, _ := TimeFromUnix(start + i*60)
			if s.Matches(tm) {
				found = append(found, tm.Unix())
			}
		}
		if len(found) <= 2 {
			t.Fatalf("%q: only %d matches in the scan", expr, len(found))
		}
		from, _ := TimeFromUnix(start - 1)
		for _, f := range found {
			n, ok := s.NextAfter(from)
			if !ok || n.Unix() != f {
				t.Fatalf("%q: NextAfter(%v) = %v, want unix %d", expr, from, n, f)
			}
			from = n
		}
		// Walking back from the last match reaches each earlier match in turn.
		back := from
		for i := len(found) - 1; i > 0; i-- {
			p, ok := s.PreviousBefore(back)
			if !ok || p.Unix() != found[i-1] {
				t.Fatalf("%q: PreviousBefore(%v) = %v, want unix %d", expr, back, p, found[i-1])
			}
			back = p
		}
	}
}
