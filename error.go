package cron

import "fmt"

// ErrorCode is a short, stable identifier for an [Error], used in JSON output.
type ErrorCode string

// The error codes.
const (
	// ErrEmpty: the expression is empty or only spaces.
	ErrEmpty ErrorCode = "empty"
	// ErrFieldCount: the expression does not have 5 fields (or 6 with seconds).
	ErrFieldCount ErrorCode = "field_count"
	// ErrUnknownShortcut: the expression starts with @ but names no supported shortcut.
	ErrUnknownShortcut ErrorCode = "unknown_shortcut"
	// ErrBadField: one field could not be read.
	ErrBadField ErrorCode = "bad_field"
	// ErrBadTime: a time could not be read.
	ErrBadTime ErrorCode = "bad_time"
)

// Error says why an expression or a time could not be read. Only the fields that belong to
// its Code are set.
type Error struct {
	Code ErrorCode
	// Input is the expression (ErrFieldCount, ErrUnknownShortcut) or time (ErrBadTime) as given.
	Input string
	// Count is the number of fields found (ErrFieldCount).
	Count int
	// Field names the field for ErrBadField, such as "hour" or "day of week"; empty otherwise.
	Field string
	// Value is the text of the bad field (ErrBadField).
	Value string
	// Reason explains the problem (ErrUnknownShortcut, ErrBadField, ErrBadTime).
	Reason string
}

// Error returns a one-line message for people.
func (e *Error) Error() string {
	switch e.Code {
	case ErrEmpty:
		return "empty expression: give 5 fields (minute hour day-of-month month day-of-week) or a shortcut such as @daily"
	case ErrFieldCount:
		s := "s"
		if e.Count == 1 {
			s = ""
		}
		return fmt.Sprintf("%s has %d field%s; expected 5 (minute hour day-of-month month day-of-week) or 6 with seconds first", quote(e.Input), e.Count, s)
	case ErrUnknownShortcut:
		return fmt.Sprintf("unknown shortcut %s: %s", quote(e.Input), e.Reason)
	case ErrBadField:
		return fmt.Sprintf("bad %s field %s: %s", e.Field, quote(e.Value), e.Reason)
	case ErrBadTime:
		return fmt.Sprintf("bad time %s: %s", quote(e.Input), e.Reason)
	}
	return string(e.Code)
}

// quote wraps s in double quotes as is, without escaping anything inside.
func quote(s string) string {
	return `"` + s + `"`
}
