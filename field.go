package cron

import (
	"fmt"
	"strconv"
	"strings"
)

// Field indexes for [ParseField].
const (
	SecondField = iota
	MinuteField
	HourField
	DayOfMonthField
	MonthField
	DayOfWeekField
)

// Part is one comma-separated piece of a field: the values First, First+Step, ... up to Last. A
// single value has First == Last. Star is set when the piece was * or */n. In the day-of-week
// field the values are as written, so 7 (Sunday) stays 7 here.
type Part struct {
	First, Last, Step int
	Star              bool
}

// Field is one parsed field. Mask has bit v set for every value v the field allows (day of week
// folds 7 into 0). Star is set when the text starts with *; see [Schedule] for how that changes
// the day-of-month and day-of-week rule.
type Field struct {
	Text  string
	Mask  uint64
	Parts []Part
	Star  bool
}

// Has reports whether the field allows value.
func (f Field) Has(value int) bool {
	return value >= 0 && value < 64 && f.Mask&(1<<uint(value)) != 0
}

// Values returns the allowed values in ascending order.
func (f Field) Values() []int {
	var out []int
	for v := 0; v < 64; v++ {
		if f.Has(v) {
			out = append(out, v)
		}
	}
	return out
}

// kind says what a field accepts: its name for messages, the value range, the range * covers,
// and the three-letter names (index 0 is nameBase).
type kind struct {
	name               string
	min, max, starLast int
	names              []string
	nameBase           int
}

var kinds = [...]kind{
	SecondField:     {name: "second", min: 0, max: 59, starLast: 59},
	MinuteField:     {name: "minute", min: 0, max: 59, starLast: 59},
	HourField:       {name: "hour", min: 0, max: 23, starLast: 23},
	DayOfMonthField: {name: "day of month", min: 1, max: 31, starLast: 31},
	MonthField: {name: "month", min: 1, max: 12, starLast: 12, nameBase: 1,
		names: []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}},
	DayOfWeekField: {name: "day of week", min: 0, max: 7, starLast: 6,
		names: []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}},
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// equalFoldASCII reports whether a and b are equal ignoring the case of ASCII letters only.
func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if upperASCII(a[i]) != upperASCII(b[i]) {
			return false
		}
	}
	return true
}

func upperASCII(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

func (k kind) bad(text, reason string) error {
	return &Error{Code: ErrBadField, Field: k.name, Value: text, Reason: reason}
}

// value reads one value: a number in the field's range, or a month or day name where allowed.
func (k kind) value(text, token string) (int, error) {
	if token == "" {
		return 0, k.bad(text, "a value is missing")
	}
	if allDigits(token) {
		if len(token) > 4 {
			return 0, k.bad(text, fmt.Sprintf("%s is out of range %d-%d", token, k.min, k.max))
		}
		n, _ := strconv.Atoi(token)
		if n < k.min || n > k.max {
			return 0, k.bad(text, fmt.Sprintf("%d is out of range %d-%d", n, k.min, k.max))
		}
		return n, nil
	}
	for i, name := range k.names {
		if equalFoldASCII(token, name) {
			return i + k.nameBase, nil
		}
	}
	if strings.ContainsAny(token, "LW#?") {
		return 0, k.bad(text, "L, W, # and ? are not supported in v1")
	}
	if len(k.names) == 0 {
		return 0, k.bad(text, fmt.Sprintf("%s is not a number from %d to %d", quote(token), k.min, k.max))
	}
	return 0, k.bad(text, fmt.Sprintf("%s is not a number from %d to %d or a name %s-%s", quote(token), k.min, k.max, k.names[0], k.names[len(k.names)-1]))
}

// part reads one comma-separated piece: *, N or A-B, each optionally followed by /STEP.
func (k kind) part(text, item string) (Part, error) {
	if item == "" {
		return Part{}, k.bad(text, "a list item is empty")
	}
	pieces := strings.Split(item, "/")
	if len(pieces) > 2 {
		return Part{}, k.bad(text, fmt.Sprintf("%s has more than one /", quote(item)))
	}
	base := pieces[0]
	step := 1
	stepped := len(pieces) == 2
	if stepped {
		s := pieces[1]
		if !allDigits(s) {
			return Part{}, k.bad(text, "the step after / must be a whole number")
		}
		span := k.starLast - k.min + 1
		step = span + 1
		if len(s) <= 4 {
			step, _ = strconv.Atoi(s)
		}
		if step == 0 {
			return Part{}, k.bad(text, "a step of 0 is not allowed")
		}
		if step > span {
			return Part{}, k.bad(text, fmt.Sprintf("the step %d is larger than the field's %d values", step, span))
		}
	}
	if base == "*" {
		return Part{First: k.min, Last: k.starLast, Step: step, Star: true}, nil
	}
	bounds := strings.Split(base, "-")
	if len(bounds) > 2 {
		return Part{}, k.bad(text, fmt.Sprintf("%s has more than one -", quote(base)))
	}
	first, err := k.value(text, bounds[0])
	if err != nil {
		return Part{}, err
	}
	if len(bounds) == 2 {
		last, err := k.value(text, bounds[1])
		if err != nil {
			return Part{}, err
		}
		if last < first {
			return Part{}, k.bad(text, fmt.Sprintf("the range %s ends before it starts", base))
		}
		return Part{First: first, Last: last, Step: step}, nil
	}
	// N/STEP runs from N to the end of the field.
	last := first
	if stepped {
		last = max(first, k.starLast)
	}
	return Part{First: first, Last: last, Step: step}, nil
}

// ParseField parses field number index ([SecondField] through [DayOfWeekField]) from text. Any
// index past [DayOfWeekField] reads as day of week. Errors are ErrBadField [*Error] values.
func ParseField(index int, text string) (Field, error) {
	k := kinds[min(max(index, 0), DayOfWeekField)]
	f := Field{Text: text, Star: strings.HasPrefix(text, "*")}
	for _, item := range strings.Split(text, ",") {
		p, err := k.part(text, item)
		if err != nil {
			return Field{}, err
		}
		for v := p.First; v <= p.Last; v += p.Step {
			bit := v
			if index >= DayOfWeekField && v == 7 {
				// Day of week 7 is Sunday, the same as 0.
				bit = 0
			}
			f.Mask |= 1 << uint(bit)
		}
		f.Parts = append(f.Parts, p)
	}
	return f, nil
}
