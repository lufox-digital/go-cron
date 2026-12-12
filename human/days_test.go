// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func TestEveryDaysSpec(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.StandardParser(), []specTest{
		{"every 2 days", "@every_start 48h"},
		{"every other day", "@every_start 48h"},
		{"every 48 hours", "@every_start 48h"},
		{"every 7 days", "@every_start 168h"},
		{"every 3 weeks", "@every_start 504h"},
		{"every 2 days from when scheduling started", "@every_start 48h"},
		{"every 2 days from Unix epoch", "@every_aligned 48h"},
		{"TZ=UTC every 2 days", "CRON_TZ=UTC @every_start 48h"},
		{"every 2 days, starting over each month", "0 0 */2 * *"},
		{"every 2 days at 9 am, starting over each month", "0 9 */2 * *"},
		{"at 9 am every 2 days, starting over each month", "0 9 */2 * *"},
		{"every 1 day", "0 0 * * *"},
		{"every 1 day at 9 am", "0 9 * * *"},
	})
	h := human.New(cron.StandardParser())
	for _, text := range []string{"every 2 days at 9 am", "at noon every 3 weeks"} {
		if _, err := h.Parse(en(text)); err != nil {
			t.Errorf("Parse(%q): %v", text, err)
		}
	}
}

func TestEveryDaysErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 2 days on Monday", human.ErrMisplacedWord, "on Monday"},
		{"every 2 weeks on Monday", human.ErrMisplacedWord, "on Monday"},
		{"every 2 days in June", human.ErrMisplacedWord, "in June"},
		{"every 2 days at 9 am in June", human.ErrMisplacedWord, "in June"},
		{"every 2 days at 9 am and 5 pm", human.ErrMisplacedWord, "at 9 am and 5 pm"},
		{"every 2 days from Unix epoch at 9 am", human.ErrMisplacedWord, "at 9 am"},
	})
	checkErrors(t, cron.StandardParser(), []errorTest{
		{"every 2 days at 9:00:30 am", cron.ErrOptionRequired, "at 9:00:30 am"},
	})
	if spec, err := human.New(cron.StandardParser()).Spec(en("every 2 days at 9 am")); spec != "" || !errors.Is(err, human.ErrNoCronForm) {
		t.Errorf("Spec = %q, %v", spec, err)
	}
}

func TestEveryDaysNext(t *testing.T) {
	t.Parallel()
	const layout = "2006-01-02 15:04:05 MST"
	for _, tt := range []struct {
		text, zone, from string // from without a zone
		want             []string
	}{
		{"every 2 days at 9 am", "UTC", "2026-12-27 10:05:20", []string{
			"2026-12-29 09:00:00 UTC", "2026-12-31 09:00:00 UTC", "2027-01-02 09:00:00 UTC",
		}},
		{"every 2 days at 9 am", "UTC", "2028-02-27 08:00:00", []string{
			"2028-02-29 09:00:00 UTC", "2028-03-02 09:00:00 UTC",
		}},
		{"every 3 weeks at noon", "UTC", "2026-12-27 10:05:20", []string{
			"2027-01-17 12:00:00 UTC", "2027-02-07 12:00:00 UTC",
		}},
		// The clocks skip 2:30 on March 14, and repeat 1:30 on November 7.
		{"every 2 days at 2:30 am", "America/New_York", "2027-03-12 01:00:00", []string{
			"2027-03-14 03:30:00 EDT", "2027-03-16 02:30:00 EDT",
		}},
		{"every 2 days at 1:30 am", "America/New_York", "2027-11-05 01:30:00", []string{
			"2027-11-07 01:30:00 EDT", "2027-11-09 01:30:00 EST",
		}},
		// The clocks skip midnight on September 6, and repeat 11 pm on April 3.
		{"every 2 days at 11:30 pm", "America/Santiago", "2026-09-04 12:00:00", []string{
			"2026-09-06 23:30:00 -03", "2026-09-08 23:30:00 -03",
		}},
		{"every 2 days at 12:30 am", "America/Santiago", "2026-09-04 12:00:00", []string{
			"2026-09-06 01:30:00 -03", "2026-09-08 00:30:00 -03",
		}},
		{"every 2 days at 11:30 pm", "America/Santiago", "2027-04-02 12:00:00", []string{
			"2027-04-04 23:30:00 -04", "2027-04-06 23:30:00 -04",
		}},
		// 10 pm on the 27th in UTC is the 28th in Tokyo.
		{"CRON_TZ=Asia/Tokyo every 2 days at 9 am", "UTC", "2026-12-27 22:00:00", []string{
			"2026-12-30 00:00:00 UTC", "2027-01-01 00:00:00 UTC",
		}},
	} {
		loc, err := time.LoadLocation(tt.zone)
		if err != nil {
			t.Fatal(err)
		}
		at, err := time.ParseInLocation("2006-01-02 15:04:05", tt.from, loc)
		if err != nil {
			t.Fatal(err)
		}
		sched, err := human.New(cron.StandardParser()).Parse(en(tt.text))
		if err != nil {
			t.Errorf("%q: %v", tt.text, err)
			continue
		}
		for _, want := range tt.want {
			at = sched.Next(at)
			if got := at.Format(layout); got != want {
				t.Errorf("%q from %s: got %s, want %s", tt.text, tt.from, got, want)
				break
			}
		}
	}
}

func TestEveryDaysPrev(t *testing.T) {
	t.Parallel()
	sched, err := human.New(cron.StandardParser()).Parse(en("every 2 days at 9 am"))
	if err != nil {
		t.Fatal(err)
	}
	withPrev, ok := sched.(cron.ScheduleWithPrev)
	if !ok {
		t.Fatal("not a ScheduleWithPrev")
	}
	from := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, want := range []int{29, 27, 25} {
		from = withPrev.Prev(from)
		if from.Day() != want || from.Hour() != 9 {
			t.Errorf("got %v, want December %d", from, want)
		}
	}
}

// TestEveryDaysInCron verifies the schedule in a scheduler.
func TestEveryDaysInCron(t *testing.T) {
	t.Parallel()
	clock := cron.NewFakeClock(time.Date(2026, 12, 27, 10, 5, 20, 0, time.UTC))
	c := cron.New(cron.WithParser(human.New(cron.StandardParser())), cron.WithClock(clock), cron.WithLocation(time.UTC))
	ran := make(chan time.Time, 1)
	if _, err := c.AddFunc(en("every 2 days at 9 am"), func() { ran <- clock.Now() }); err != nil {
		t.Fatal(err)
	}
	c.Start()
	defer c.Stop()
	for _, want := range []int{29, 31} {
		clock.BlockUntil(1)
		clock.Set(time.Date(2026, 12, want, 9, 0, 0, 0, time.UTC))
		select {
		case got := <-ran:
			if got.Day() != want {
				t.Errorf("ran at %v, want December %d", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("did not run on December %d", want)
		}
	}
}
