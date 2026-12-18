// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"slices"
	"testing"
	"time"
)

// TestAnalyzeSpecDSTWarnings checks the warnings about runs that a
// daylight-saving change moves, drops, merges or repeats (#507), in both
// hemispheres, in a zone that changes by 30 minutes, with DSTSkip, in zones
// without changes, and in a zone whose rules changed.
func TestAnalyzeSpecDSTWarnings(t *testing.T) {
	pinDescribeYear(t)
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	std := Minute | Hour | Dom | Month | Dow | Descriptor
	for _, tt := range []struct {
		opts  ParseOption
		spec  string
		sched *time.Location // WithSchedulerLocation, nil for none
		now   string         // describeNow, noon UTC of a date; "" is 2026-01-01
		want  []string
	}{
		{std, "CRON_TZ=America/New_York 30 2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std | DSTSkip, "CRON_TZ=America/New_York 30 2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am does not run",
		}},
		{std | RobfigCompat, "CRON_TZ=America/New_York 30 2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am does not run",
		}},
		{std, "CRON_TZ=America/New_York */15 2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2 am, 2:15 am, 2:30 am, and 2:45 am run once, at 3 am",
		}},
		{std, "CRON_TZ=America/New_York 0,30 1 * * *", nil, "", []string{
			"on 2026-11-01 the clock repeats 1 am to 2 am in America/New_York: 1 am and 1:30 am run once each, in the first copy",
		}},
		{std, "CRON_TZ=America/New_York @hourly", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2 am does not run; 3 am runs as usual",
			"on 2026-11-01 the clock repeats 1 am to 2 am in America/New_York: 1 am runs in both copies",
		}},
		{std, "CRON_TZ=America/New_York */5 1-2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2 am, 2:05 am, 2:10 am, and 9 more run once, at 3 am",
			"on 2026-11-01 the clock repeats 1 am to 2 am in America/New_York: 1 am, 1:05 am, 1:10 am, and 9 more run in both copies",
		}},
		{std | Second, "CRON_TZ=America/New_York 59 59 1 * * *", nil, "", []string{
			"on 2026-11-01 the clock repeats 1 am to 2 am in America/New_York: 1:59:59 am runs once, in the first copy",
		}},
		// Every second of the repeated hour runs in both copies: the walk
		// takes all 7200 runs.
		{std | Second, "CRON_TZ=America/New_York * * 1,2 * * *", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2 am, 2:00:01 am, 2:00:02 am, and 3597 more run once, at 3 am",
			"on 2026-11-01 the clock repeats 1 am to 2 am in America/New_York: 1 am, 1:00:01 am, 1:00:02 am, and 3597 more run in both copies",
		}},
		// Both change days of 2026 are Sundays.
		{std, "CRON_TZ=America/New_York 30 2 * * MON", nil, "", nil},
		{std, "CRON_TZ=America/New_York 30 2 * * SUN", nil, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std, "CRON_TZ=Australia/Lord_Howe 15 2 * * *", nil, "", []string{
			"on 2026-10-04 the clock skips 2 am to 2:30 am in Australia/Lord_Howe: 2:15 am runs at 2:45 am",
		}},
		{std, "CRON_TZ=Australia/Lord_Howe */20 * * * *", nil, "", []string{
			"on 2026-04-05 the clock repeats 1:30 am to 2 am in Australia/Lord_Howe: 1:40 am runs once, in the first copy",
			"on 2026-10-04 the clock skips 2 am to 2:30 am in Australia/Lord_Howe: 2 am and 2:20 am run once, at 2:30 am",
		}},
		{std, "CRON_TZ=Australia/Sydney 30 2 * * *", nil, "", []string{
			"on 2026-04-05 the clock repeats 2 am to 3 am in Australia/Sydney: 2:30 am runs once, in the first copy",
			"on 2026-10-04 the clock skips 2 am to 3 am in Australia/Sydney: 2:30 am runs at 3:30 am",
		}},
		{std, "CRON_TZ=America/Santiago 30 23 * * *", nil, "", []string{
			"on 2026-04-04 the clock repeats 11 pm to midnight in America/Santiago: 11:30 pm runs once, in the first copy",
		}},
		// 11:30 pm also runs an hour later, at 12:30 am: a rhythm through
		// both copies (ADR-027).
		{std, "CRON_TZ=America/Santiago 30 0,23 * * *", nil, "", []string{
			"on 2026-04-04 the clock repeats 11 pm to midnight in America/Santiago: 11:30 pm runs in both copies",
			"on 2026-09-06 the clock skips midnight to 1 am in America/Santiago: 12:30 am runs at 1:30 am",
		}},
		// Brazil left daylight saving time after the summer of 2018/2019.
		{std, "CRON_TZ=America/Sao_Paulo 30 0,23 * * *", nil, "2018-01-01", []string{
			"on 2018-02-17 the clock repeats 11 pm to midnight in America/Sao_Paulo: 11:30 pm runs in both copies",
			"on 2018-11-04 the clock skips midnight to 1 am in America/Sao_Paulo: 12:30 am runs at 1:30 am",
		}},
		{std, "CRON_TZ=America/Sao_Paulo 30 0,23 * * *", nil, "2019-01-01", []string{
			"on 2019-02-16 the clock repeats 11 pm to midnight in America/Sao_Paulo: 11:30 pm runs in both copies",
		}},
		{std, "CRON_TZ=America/Sao_Paulo 30 0,23 * * *", nil, "", nil},
		{std, "CRON_TZ=Asia/Tokyo 30 2 * * *", nil, "", nil},
		{std, "CRON_TZ=UTC 30 2 * * *", nil, "", nil},
		// No time in the gap or the repeated hour.
		{std, "CRON_TZ=America/New_York 30 3 * * *", nil, "", nil},
		// Warnings are for the changes in the 12 months from now: in
		// December, those of the next year.
		{std, "CRON_TZ=America/New_York 30 2 * * *", nil, "2026-12-18", []string{
			"on 2027-03-14 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std, "CRON_TZ=America/New_York 0,30 1 * * *", nil, "2026-12-18", []string{
			"on 2027-11-07 the clock repeats 1 am to 2 am in America/New_York: 1 am and 1:30 am run once each, in the first copy",
		}},
		// The window is 12 months: the change of 2027-03-14 is in it from
		// 2026-03-20, and not from 2026-03-07, a day before the change of
		// 2026.
		{std, "CRON_TZ=America/New_York 30 2 * * *", nil, "2026-03-20", []string{
			"on 2027-03-14 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std, "CRON_TZ=America/New_York 30 2 * * *", nil, "2026-03-07", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		// A spec that starts in 2027 gets the warning in the December before,
		// and none for the changes of 2026. (Its run ahead comes from the
		// real clock, so the years run on to 2099.)
		{std | Year, "CRON_TZ=America/New_York 30 2 * * * 2027-2099", nil, "2026-12-18", []string{
			"on 2027-03-14 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std | Year, "CRON_TZ=America/New_York 30 2 * * * 2027-2099", nil, "2025-12-18", nil},
		// A spec without a zone is read in the scheduler's, if given.
		{std, "30 2 * * *", nil, "", nil},
		{std, "30 2 * * *", ny, "", []string{
			"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am",
		}},
		{std, "CRON_TZ=Asia/Tokyo 30 2 * * *", ny, "", nil},
		// An interval counts elapsed time.
		{std, "@every 1h", ny, "", nil},
	} {
		setDescribeNow(t, tt.now)
		var opts []DescribeOption
		if tt.sched != nil {
			opts = append(opts, WithSchedulerLocation(tt.sched))
		}
		r := NewParser(tt.opts).AnalyzeSpec(tt.spec, opts...)
		if !r.Valid {
			t.Errorf("%q: %v", tt.spec, r.Error)
			continue
		}
		if !slices.Equal(r.Warnings, tt.want) {
			t.Errorf("%q (scheduler zone %v, now %q):\n got %q\nwant %q", tt.spec, tt.sched, tt.now, r.Warnings, tt.want)
		}
	}

	// The package functions analyze with Parser.AnalyzeSpec too.
	setDescribeNow(t, "")
	want := []string{"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:30 am runs at 3:30 am"}
	if got := AnalyzeSpec("CRON_TZ=America/New_York 30 2 * * *").Warnings; !slices.Equal(got, want) {
		t.Errorf("AnalyzeSpec: got %q, want %q", got, want)
	}
	want = []string{"on 2026-03-08 the clock skips 2 am to 3 am in America/New_York: 2:54 am runs at 3:54 am"}
	if got := AnalyzeSpecWithHash("CRON_TZ=America/New_York H 2 * * *", std|Hash, "job-a").Warnings; !slices.Equal(got, want) {
		t.Errorf("AnalyzeSpecWithHash: got %q, want %q", got, want)
	}
}

// setDescribeNow sets describeNow to noon UTC of date, or of 2026-01-01 for
// "", a time on that date in the zones the tests use.
func setDescribeNow(t *testing.T, date string) {
	t.Helper()
	if date == "" {
		date = "2026-01-01"
	}
	now, err := time.Parse(time.DateOnly, date)
	if err != nil {
		t.Fatal(err)
	}
	describeNow = func() time.Time { return now.Add(12 * time.Hour) }
}
