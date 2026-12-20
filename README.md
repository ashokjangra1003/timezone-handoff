# Timezone Handoff

Find shared working hours for a Bangkok team and colleagues abroad.

**Go 1.22+** · Standard library · Time zones

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers Bangkok and Berlin in winter. To try your own data, send one JSON object to standard input.

```json
{"date":"2026-01-12","teams":[{"zone":"Asia/Bangkok","start":9,"end":17},{"zone":"Europe/Berlin","start":9,"end":17}]}
```

The result is written to standard output.

```json
["08:00Z","09:00Z"]
```

## How it works

Enter a UTC date, IANA zone names and local office hours in whole hours. Each output string marks the UTC start of an hour whose starting instant falls within every local workday. Overnight shifts, weekends and holidays are outside this model. The Go timezone database is embedded.

Read [the implementation](shared_hours.go) and [the test cases](shared_hours_test.go) together. The tests also cover Berlin summer time and unknown zone. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Support half-hour increments and include local day-of-week rules.
