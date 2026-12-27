package cron

// SearchYears is how many years [Schedule.NextAfter] and [Schedule.PreviousBefore] look ahead or
// back. The Gregorian calendar repeats every 400 years, so a schedule with no run in this
// window, such as "0 0 30 2 *" (February 30), never runs. The search also stops at the years 1
// and 9999.
const SearchYears = 400

// DayMatches reports whether a date matches the month, day-of-month and day-of-week fields.
// weekday is 0 for Sunday. When both day fields are restricted (neither starts with *), either
// may match.
func (s *Schedule) DayMatches(month, day, weekday int) bool {
	if !s.Month.Has(month) {
		return false
	}
	byDay := s.DayOfMonth.Has(day)
	byWeekday := s.DayOfWeek.Has(weekday)
	if s.DayOfMonth.Star || s.DayOfWeek.Star {
		return byDay && byWeekday
	}
	return byDay || byWeekday
}

// Matches reports whether the schedule runs at t, to the second (a 5-field schedule runs at
// second 0).
func (s *Schedule) Matches(t Time) bool {
	return s.Second.Has(t.Second) && s.Minute.Has(t.Minute) && s.Hour.Has(t.Hour) &&
		s.DayMatches(t.Month, t.Day, t.Weekday())
}

// firstTimeFrom returns the first time of day at or after begin (seconds since midnight) the
// time fields allow.
func (s *Schedule) firstTimeFrom(begin int) (int, bool) {
	bh, bm, bs := begin/3600, begin/60%60, begin%60
	for h := bh; h < 24; h++ {
		if !s.Hour.Has(h) {
			continue
		}
		m0 := 0
		if h == bh {
			m0 = bm
		}
		for m := m0; m < 60; m++ {
			if !s.Minute.Has(m) {
				continue
			}
			s0 := 0
			if h == bh && m == bm {
				s0 = bs
			}
			for sec := s0; sec < 60; sec++ {
				if s.Second.Has(sec) {
					return h*3600 + m*60 + sec, true
				}
			}
		}
	}
	return 0, false
}

// lastTimeUntil returns the last time of day at or before end (seconds since midnight) the time
// fields allow.
func (s *Schedule) lastTimeUntil(end int) (int, bool) {
	eh, em, es := end/3600, end/60%60, end%60
	for h := eh; h >= 0; h-- {
		if !s.Hour.Has(h) {
			continue
		}
		m0 := 59
		if h == eh {
			m0 = em
		}
		for m := m0; m >= 0; m-- {
			if !s.Minute.Has(m) {
				continue
			}
			s0 := 59
			if h == eh && m == em {
				s0 = es
			}
			for sec := s0; sec >= 0; sec-- {
				if s.Second.Has(sec) {
					return h*3600 + m*60 + sec, true
				}
			}
		}
	}
	return 0, false
}

// NextAfter returns the first run strictly after t. ok is false when there is none within
// [SearchYears] (or before the end of year 9999).
func (s *Schedule) NextAfter(t Time) (next Time, ok bool) {
	day := t.Days()
	begin := t.SecondOfDay() + 1
	if begin == 86400 {
		day++
		begin = 0
	}
	last := DaysFromCivil(min(t.Year+SearchYears, MaxYear), 12, 31)
	for day <= last {
		d := CivilFromDays(day)
		if !s.Month.Has(d.Month) {
			// Skip to the first of the next month.
			if d.Month == 12 {
				day = DaysFromCivil(d.Year+1, 1, 1)
			} else {
				day = DaysFromCivil(d.Year, d.Month+1, 1)
			}
			begin = 0
			continue
		}
		if s.DayMatches(d.Month, d.Day, WeekdayOfDays(day)) {
			if sod, found := s.firstTimeFrom(begin); found {
				return at(day, sod), true
			}
		}
		day++
		begin = 0
	}
	return Time{}, false
}

// PreviousBefore returns the last run strictly before t. ok is false when there is none within
// [SearchYears] (or after the start of year 1).
func (s *Schedule) PreviousBefore(t Time) (prev Time, ok bool) {
	day := t.Days()
	end := 86399
	if sod := t.SecondOfDay(); sod == 0 {
		day--
	} else {
		end = sod - 1
	}
	firstYear := MinYear
	if t.Year > SearchYears+MinYear {
		firstYear = t.Year - SearchYears
	}
	first := DaysFromCivil(firstYear, 1, 1)
	for day >= first {
		d := CivilFromDays(day)
		if !s.Month.Has(d.Month) {
			// Skip to the last day of the previous month.
			day = DaysFromCivil(d.Year, d.Month, 1) - 1
			end = 86399
			continue
		}
		if s.DayMatches(d.Month, d.Day, WeekdayOfDays(day)) {
			if found, ok := s.lastTimeUntil(end); ok {
				return at(day, found), true
			}
		}
		day--
		end = 86399
	}
	return Time{}, false
}

// NextRuns returns up to count runs strictly after t, earliest first. Fewer come back when the
// search window runs out; none for a schedule that never runs.
func (s *Schedule) NextRuns(t Time, count int) []Time {
	var out []Time
	for len(out) < count {
		n, ok := s.NextAfter(t)
		if !ok {
			break
		}
		out = append(out, n)
		t = n
	}
	return out
}

// IsPossible reports whether the schedule ever runs. It does not when its days cannot exist, as
// in "0 0 30 2 *" or "0 0 31 4,6,9,11 *".
func (s *Schedule) IsPossible() bool {
	// Any 400 consecutive years cover every date and weekday combination.
	_, ok := s.NextAfter(Time{Year: 1999, Month: 12, Day: 31, Hour: 23, Minute: 59, Second: 59})
	return ok
}
