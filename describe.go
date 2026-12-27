package cron

import (
	"fmt"
	"strconv"
	"strings"
)

var monthNames = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

var dayNames = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func monthName(v int) string { return monthNames[v-1] }

func dayName(v int) string { return dayNames[v%7] }

func twoDigits(n int) string { return fmt.Sprintf("%02d", n) }

func ordinal(n int) string {
	suffix := "th"
	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suffix = "st"
	case n%10 == 2:
		suffix = "nd"
	case n%10 == 3:
		suffix = "rd"
	}
	return strconv.Itoa(n) + suffix
}

// joinLast joins items as "a", "a <word> b" or "a, b <word> c".
func joinLast(items []string, word string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " " + word + " " + items[len(items)-1]
}

func andList(items []string) string { return joinLast(items, "and") }

func orList(items []string) string { return joinLast(items, "or") }

// singles returns the values when every part is one value, in the order written.
func singles(f Field) ([]int, bool) {
	out := make([]int, 0, len(f.Parts))
	for _, p := range f.Parts {
		if p.First != p.Last {
			return nil, false
		}
		out = append(out, p.First)
	}
	return out, true
}

func single(f Field) (int, bool) {
	if len(f.Parts) == 1 && f.Parts[0].First == f.Parts[0].Last {
		return f.Parts[0].First, true
	}
	return 0, false
}

// every reports whether the field is * on its own.
func every(f Field) bool {
	return len(f.Parts) == 1 && f.Parts[0].Star && f.Parts[0].Step == 1
}

// starStep returns n when the field is */n on its own (n > 1), else 0.
func starStep(f Field) int {
	if len(f.Parts) == 1 && f.Parts[0].Star && f.Parts[0].Step > 1 {
		return f.Parts[0].Step
	}
	return 0
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

func mapNames(vs []int, name func(int) string) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = name(v)
	}
	return out
}

// unitPhrase returns a phrase for a second, minute or hour field.
func unitPhrase(f Field, unit string) string {
	if len(f.Parts) == 1 {
		p := f.Parts[0]
		switch {
		case p.Star && p.Step == 1:
			return "every " + unit
		case p.Star:
			return fmt.Sprintf("every %d %ss", p.Step, unit)
		case p.First == p.Last:
			return fmt.Sprintf("at %s %d", unit, p.First)
		case p.Step == 1:
			return fmt.Sprintf("every %s from %d through %d", unit, p.First, p.Last)
		}
		return fmt.Sprintf("every %d %ss from %d through %d", p.Step, unit, p.First, p.Last)
	}
	if vs, ok := singles(f); ok {
		return fmt.Sprintf("at %ss %s", unit, andList(mapNames(vs, strconv.Itoa)))
	}
	return fmt.Sprintf("at %ss %s", unit, f.Text)
}

func clock(h, m, sec int, withSeconds bool) string {
	if withSeconds {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", h, m)
}

func timePhrases(s *Schedule) []string {
	sec, singleSecond := single(s.Second)
	zeroSecond := singleSecond && sec == 0
	minute, singleMinute := single(s.Minute)
	// Fixed times of day: "At 09:00" or "At 09:00 and 17:00".
	if hours, ok := singles(s.Hour); ok && singleSecond && singleMinute {
		times := make([]string, len(hours))
		for i, h := range hours {
			times[i] = clock(h, minute, sec, sec != 0)
		}
		return []string{"At " + andList(times)}
	}
	var out []string
	// Minutes past every hour (or every nth hour).
	if zeroSecond && singleMinute && (every(s.Hour) || starStep(s.Hour) > 0) {
		n := starStep(s.Hour)
		if minute == 0 {
			if n == 0 {
				return []string{"Every hour"}
			}
			return []string{fmt.Sprintf("Every %d hours", n)}
		}
		out = append(out, fmt.Sprintf("At %s past the hour", plural(minute, "minute")))
		if n > 0 {
			out = append(out, fmt.Sprintf("every %d hours", n))
		}
		return out
	}
	if !zeroSecond {
		if singleSecond && every(s.Minute) {
			out = append(out, fmt.Sprintf("at %s past the minute", plural(sec, "second")))
		} else {
			out = append(out, unitPhrase(s.Second, "second"))
		}
	}
	if singleMinute {
		out = append(out, fmt.Sprintf("at %s past the hour", plural(minute, "minute")))
	} else if !(every(s.Minute) && !zeroSecond) {
		out = append(out, unitPhrase(s.Minute, "minute"))
	}
	if every(s.Hour) {
		return out
	}
	if h, ok := single(s.Hour); ok {
		out = append(out, fmt.Sprintf("between %s:00 and %s:59", twoDigits(h), twoDigits(h)))
	} else if len(s.Hour.Parts) == 1 && s.Hour.Parts[0].Step == 1 {
		p := s.Hour.Parts[0]
		out = append(out, fmt.Sprintf("between %s:00 and %s:59", twoDigits(p.First), twoDigits(p.Last)))
	} else if hours, ok := singles(s.Hour); ok {
		out = append(out, "during hours "+andList(mapNames(hours, twoDigits)))
	} else {
		out = append(out, unitPhrase(s.Hour, "hour"))
	}
	return out
}

func dayOfMonthPhrase(f Field) string {
	if d, ok := single(f); ok {
		return fmt.Sprintf("on day %d of the month", d)
	}
	if ds, ok := singles(f); ok {
		return fmt.Sprintf("on days %s of the month", andList(mapNames(ds, strconv.Itoa)))
	}
	if len(f.Parts) == 1 {
		p := f.Parts[0]
		switch {
		case p.Star:
			return fmt.Sprintf("on every %s day of the month", ordinal(p.Step))
		case p.Step == 1:
			return fmt.Sprintf("on days %d through %d of the month", p.First, p.Last)
		}
		return fmt.Sprintf("on every %s day from day %d through %d of the month", ordinal(p.Step), p.First, p.Last)
	}
	return fmt.Sprintf("on days %s of the month", f.Text)
}

// plainRange reports whether the field is one range with no step, such as 1-5.
func plainRange(f Field) bool {
	return len(f.Parts) == 1 && !f.Parts[0].Star && f.Parts[0].Step == 1
}

// weekdays names the days as a noun: "Monday", "Monday or Friday", "Monday through Friday".
func weekdays(f Field) string {
	if ds, ok := singles(f); ok {
		return orList(mapNames(ds, dayName))
	}
	if plainRange(f) {
		return dayName(f.Parts[0].First) + " through " + dayName(f.Parts[0].Last)
	}
	return orList(mapNames(f.Values(), dayName))
}

func dayOfWeekPhrase(f Field) string {
	if ds, ok := singles(f); ok {
		return "on " + andList(mapNames(ds, dayName))
	}
	if plainRange(f) {
		return weekdays(f)
	}
	return "on " + weekdays(f)
}

func monthPhrase(f Field) string {
	if ms, ok := singles(f); ok {
		return "in " + andList(mapNames(ms, monthName))
	}
	if len(f.Parts) == 1 {
		p := f.Parts[0]
		if p.Star {
			return fmt.Sprintf("in every %s month", ordinal(p.Step))
		}
		if p.Step == 1 {
			return monthName(p.First) + " through " + monthName(p.Last)
		}
	}
	return "in " + andList(mapNames(f.Values(), monthName))
}

func dayPhrases(s *Schedule) []string {
	dom := !every(s.DayOfMonth)
	dow := !every(s.DayOfWeek)
	// "on January 1"
	if !dow {
		d, okD := single(s.DayOfMonth)
		m, okM := single(s.Month)
		if okD && okM {
			return []string{fmt.Sprintf("on %s %d", monthName(m), d)}
		}
	}
	var out []string
	switch {
	case dom && dow && (s.DayOfMonth.Star || s.DayOfWeek.Star):
		out = append(out, dayOfMonthPhrase(s.DayOfMonth)+" if it is "+weekdays(s.DayOfWeek))
	case dom && dow:
		out = append(out, dayOfMonthPhrase(s.DayOfMonth)+" or "+dayOfWeekPhrase(s.DayOfWeek))
	case dom:
		out = append(out, dayOfMonthPhrase(s.DayOfMonth))
	case dow:
		out = append(out, dayOfWeekPhrase(s.DayOfWeek))
	}
	if !every(s.Month) {
		out = append(out, monthPhrase(s.Month))
	}
	return out
}

// Describe returns the schedule in plain English, such as "At 09:00 on Monday" or
// "Every 15 minutes, between 09:00 and 17:59, Monday through Friday". Times are 24-hour. A
// schedule that never runs says so at the end.
func (s *Schedule) Describe() string {
	var b strings.Builder
	for _, p := range append(timePhrases(s), dayPhrases(s)...) {
		switch {
		case b.Len() == 0:
			// Capitalize the first phrase.
			if p != "" && p[0] >= 'a' && p[0] <= 'z' {
				p = string(p[0]-32) + p[1:]
			}
			b.WriteString(p)
		case strings.HasPrefix(p, "on ") || strings.HasPrefix(p, "in "):
			b.WriteString(" " + p)
		default:
			b.WriteString(", " + p)
		}
	}
	if !s.IsPossible() {
		b.WriteString(" (never runs: no such date)")
	}
	return b.String()
}
