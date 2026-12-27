# go-cron

A Go library and command-line tool for cron expressions. It parses an expression such as `*/15 9-17 * * MON-FRI`, checks it, lists the next (or previous) run times after a given time, and describes it in plain English.

This is the Go version of [blood-cron](https://github.com/coreyhaines31/blood-cron), with the same behavior, command line and output. There is also a Rust version, [rust-cron](https://github.com/coreyhaines31/rust-cron).

It is a library, not a job runner: it never schedules, waits for or executes anything. It makes no network calls, needs no account, and collects nothing.

## What it does

- Parses the standard 5 fields: minute, hour, day of month, month, day of week.
- Each field takes `*`, numbers, lists (`1,2,3`), ranges (`1-5`), steps (`*/15`, `1-10/2`, and `5/15`, meaning 5 to the end of the field in steps of 15), month names `JAN`-`DEC` and day names `SUN`-`SAT` in any case. Day of week takes 0-7, where both 0 and 7 are Sunday.
- Expands the shortcuts `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight` and `@hourly`.
- **Accepts an optional 6-field form with seconds first**, such as `30 */20 * * * *` (second 30 of every 20th minute). A 5-field expression runs at second 0.
- Validates expressions and names the field that is wrong: `bad hour field "25": 25 is out of range 0-23`.
- Lists the next N run times strictly after a start time, and the previous run times strictly before one.
- Describes an expression in English, such as `At 09:00 on Monday` or `Every 15 minutes, between 09:00 and 17:59, Monday through Friday`.

### The day-of-month and day-of-week rule

This follows Vixie cron (the cron on most Linux systems). When **both** day of month and day of week are restricted, a day matches if **either** one matches: `0 0 13 * FRI` runs on the 13th of every month **and** on every Friday. When only one is restricted, the other is ignored.

A day field counts as unrestricted when its text starts with `*`. So `0 0 */2 * MON` means odd-numbered days that are also Mondays (both must match), again as in Vixie cron.

### Time zones

There are none in v1. Every time is a wall-clock time with no offset: read it as UTC, or as naive local time. Daylight-saving gaps and repeats are not handled. On the command line, an omitted `--from` means the current UTC time; the host time zone is never used. Times with offsets such as `+02:00` are refused; a trailing `Z` is accepted.

### Impossible dates

A schedule such as `0 0 30 2 *` (February 30) or `0 0 31 4,6,9,11 *` never runs. The search looks at most 400 years ahead or back, the length of the Gregorian calendar's full cycle, so a schedule with no run in that window can never run. It returns no runs instead of looping. The search also stops at the years 1 and 9999.

## Build

You need Go 1.24 or newer. There are no other dependencies: the library and the command line use only the Go standard library.

```sh
go test ./...
go build -o cron ./cmd/cron
sh tools/smoke.sh ./cron
```

Or install the command with `go install github.com/coreyhaines31/go-cron/cmd/cron@latest`.

The module is `github.com/coreyhaines31/go-cron`. The repository root is the library (package `cron`, with no file, network or clock access), and `cmd/cron` is the command-line tool.

## Command line

```text
cron next EXPR [--from TIME] [--count N] [--json]
cron prev EXPR [--from TIME] [--count N] [--json]
cron validate EXPR [--json]
cron describe EXPR [--json]
cron --help | cron COMMAND --help | cron --version
```

`TIME` is `YYYY-MM-DD`, `YYYY-MM-DDTHH:MM` or `YYYY-MM-DDTHH:MM:SS` (a space works in place of `T`). `--count` is 1 to 1000; `next` lists 5 by default and `prev` lists 1, latest first. Options may come before or after `EXPR`; put `--` before an expression that starts with `-`.

```console
$ cron next "*/15 9-17 * * MON-FRI" --from 2026-12-26T08:00:00 --count 5
2026-12-28T09:00:00
2026-12-28T09:15:00
2026-12-28T09:30:00
2026-12-28T09:45:00
2026-12-28T10:00:00

$ cron prev "0 0 1 * *" --from 2026-12-26T08:00:00 --count 2
2026-12-01T00:00:00
2026-11-01T00:00:00

$ cron validate "0 0 1 * *"
valid: 0 0 1 * *
At 00:00 on day 1 of the month

$ cron describe "@daily"
At 00:00

$ cron validate "0 25 * * *"
error: bad hour field "25": 25 is out of range 0-23

$ cron next "0 0 30 2 *" --from 2026-01-01
error: "0 0 30 2 *" has no run within 400 years after 2026-01-01T00:00:00
```

Exit status: **0** on success, **1** for an invalid expression or time or when no run is found, **2** for a usage error (unknown command or flag, missing argument, `--count` out of range).

### JSON

Add `--json` to any command. Errors then go to standard output as JSON too, with the same exit status.

```console
$ cron next "@weekly" --from 2026-12-26T08:00:00 --count 2 --json
{"expression":"@weekly","fields":"0 0 * * 0","from":"2026-12-26T08:00:00","runs":["2026-12-27T00:00:00","2027-01-03T00:00:00"]}

$ cron validate "@hourly" --json
{"valid":true,"expression":"@hourly","fields":"0 * * * *","has_seconds":false,"possible":true,"description":"Every hour"}

$ cron describe "@daily" --json
{"expression":"@daily","fields":"0 0 * * *","description":"At 00:00"}

$ cron validate "0 25 * * *" --json
{"valid":false,"error":{"code":"bad_field","field":"hour","message":"bad hour field \"25\": 25 is out of range 0-23","input":"0 25 * * *"}}
```

Error codes: `empty`, `field_count`, `unknown_shortcut`, `bad_field`, `bad_time` and `no_runs`. `field` is one of `second`, `minute`, `hour`, `day of month`, `month` or `day of week`, or empty when the error is not about one field.

## Library

```sh
go get github.com/coreyhaines31/go-cron
```

Until there is a release tag, `go get` picks a pseudo-version for the latest commit; pin one with `go get github.com/coreyhaines31/go-cron@<commit-sha>`.

```go
package main

import (
	"fmt"
	"os"

	cron "github.com/coreyhaines31/go-cron"
)

func main() {
	s, err := cron.Parse("*/15 9-17 * * MON-FRI")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	from, err := cron.ParseTime("2026-12-26T08:00:00")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	for _, t := range s.NextRuns(from, 3) {
		fmt.Println(t.Format())
	}
	if p, ok := s.PreviousBefore(from); ok {
		fmt.Println("previous:", p.Format())
	}
	fmt.Println(s.Describe())
}
```

prints

```text
2026-12-28T09:00:00
2026-12-28T09:15:00
2026-12-28T09:30:00
previous: 2026-12-25T17:45:00
Every 15 minutes, between 09:00 and 17:59, Monday through Friday
```

The main parts of the API:

| Item | What it does |
|---|---|
| `cron.Parse(string) (*Schedule, error)` | Parses a 5- or 6-field expression or a shortcut. |
| `cron.IsValid(string) bool` | Whether `Parse` would succeed. |
| `cron.Shortcut(string) string` | The fields a shortcut stands for, such as `"0 0 * * *"` for `@daily`, or `""`. |
| `Schedule.NextAfter(Time) (Time, bool)` | The first run strictly after a time; `false` when there is none. |
| `Schedule.NextRuns(Time, int) []Time` | Up to N runs after a time, earliest first. |
| `Schedule.PreviousBefore(Time) (Time, bool)` | The last run strictly before a time; `false` when there is none. |
| `Schedule.Matches(Time) bool` | Whether the schedule runs at that second. |
| `Schedule.IsPossible() bool` | Whether it ever runs (false for February 30). |
| `Schedule.Describe() string` | The schedule in English, 24-hour times. |
| `Schedule.Source`, `.Fields`, `.HasSeconds` | The expression as given, its expanded fields, and whether it had seconds. |
| `Schedule.Minute` (and `.Second`, `.Hour`, `.DayOfMonth`, `.Month`, `.DayOfWeek`) | Each parsed `Field`, with `.Has(v)`, `.Values()` and the `Parts` as written. |
| `cron.Time` | A wall-clock time to the second: `Year`, `Month`, `Day`, `Hour`, `Minute`, `Second`. |
| `cron.ParseTime(string)`, `cron.NewTime(...)`, `Time.Format()` | Read, build and write ISO 8601 times without offsets. |
| `Time.Weekday()`, `Time.Unix()`, `cron.TimeFromUnix(int64)` | Day of week (0 is Sunday) and conversion to and from Unix seconds as UTC. |
| `*cron.Error` with `.Code`, `.Field` and `.Error()` | Why an expression or time was refused. Every error from `Parse`, `ParseTime`, `NewTime` and `TimeFromUnix` is a `*cron.Error`. |

## Limits of v1

- No time zones or daylight-saving handling; times are UTC or naive local time.
- No `L`, `W`, `#` or `?` (Quartz and some other crons); they are refused with a clear message.
- No year field and no 7-field Quartz form.
- `@reboot` is refused, since it has no run times.
- Descriptions are English only, with 24-hour times. Unusual mixes of lists and steps fall back to the field text, such as `At minutes 1-5,*/20`.
- Times run from year 1 to year 9999.

## Data and license

No data is bundled. Field ranges, names and calendar rules (Gregorian leap years, days per month, day of the week) are computed in code from the standard cron and calendar definitions.

The code is under the MIT license; see [LICENSE](LICENSE). Copyright (c) 2026 Corey Haines.

## Development

`go test ./...` runs the library and CLI tests; CI also runs `gofmt`, `go vet`, `go test -race` and `tools/smoke.sh`. They cover steps, ranges, lists, names, shortcuts, the seconds form, month and year rollover, leap days (including 2100, which is not a leap year), the either-match day rule, impossible dates, invalid fields and values, and CLI output, usage errors and exit codes. Expected run times come from a separate brute-force reference, and one test checks `NextAfter` and `PreviousBefore` against a minute-by-minute scan. Tests are local and use no network.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed
