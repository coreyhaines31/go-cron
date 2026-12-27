package cron_test

import (
	"fmt"

	cron "github.com/coreyhaines31/go-cron"
)

func Example() {
	s, err := cron.Parse("*/15 9-17 * * MON-FRI")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	from, err := cron.ParseTime("2026-12-26T08:00:00")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for _, t := range s.NextRuns(from, 3) {
		fmt.Println(t.Format())
	}
	if p, ok := s.PreviousBefore(from); ok {
		fmt.Println("previous:", p.Format())
	}
	fmt.Println(s.Describe())
	// Output:
	// 2026-12-28T09:00:00
	// 2026-12-28T09:15:00
	// 2026-12-28T09:30:00
	// previous: 2026-12-25T17:45:00
	// Every 15 minutes, between 09:00 and 17:59, Monday through Friday
}

func ExampleParse_error() {
	_, err := cron.Parse("0 25 * * *")
	if e, ok := err.(*cron.Error); ok {
		fmt.Println(e.Code, e.Field)
		fmt.Println(e)
	}
	// Output:
	// bad_field hour
	// bad hour field "25": 25 is out of range 0-23
}
