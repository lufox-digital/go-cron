// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"fmt"
	"time"

	cron "github.com/netresearch/go-cron"
)

// everyDays is a schedule that runs every n days, at the time of a daily
// schedule. It counts from the last run, or the start of the scheduler.
type everyDays struct {
	n     int
	daily *cron.SpecSchedule
}

var _ cron.ScheduleWithPrev = everyDays{}

// Next returns the first run on or after the day that is n days after t.
func (s everyDays) Next(t time.Time) time.Time {
	local := s.in(t)
	day := noon(local, s.n)
	next := s.daily.Next(noon(local, s.n-1))
	for !next.IsZero() && next.Before(day) && next.Day() != day.Day() {
		next = s.daily.Next(next)
	}
	return next.In(t.Location())
}

// Prev returns the last run on or before the day that is n days before t.
func (s everyDays) Prev(t time.Time) time.Time {
	local := s.in(t)
	day := noon(local, -s.n)
	prev := s.daily.Prev(noon(local, 1-s.n))
	for !prev.IsZero() && prev.After(day) && prev.Day() != day.Day() {
		prev = s.daily.Prev(prev)
	}
	return prev.In(t.Location())
}

// in returns t in the zone of the schedule.
func (s everyDays) in(t time.Time) time.Time {
	if s.daily.Location == time.Local {
		return t // the zone of the scheduler
	}
	return t.In(s.daily.Location)
}

// noon returns noon of the day that is n days after t. Unlike midnight, it
// is there on every day.
func noon(t time.Time, n int) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day+n, 12, 0, 0, 0, t.Location())
}

// isCountedDays reports whether rep is a number of days from the last run.
func (rep *repeat) isCountedDays() bool {
	return rep != nil && rep.unit == unitDay && rep.n > 1 && rep.origin == ""
}

// everyDays returns the schedule for a phrase with isCountedDays and a time.
func (p Parser) everyDays(ph *phrase) (cron.Schedule, error) {
	if err := ph.checkRepeat(); err != nil {
		return nil, err
	}
	daily := *ph
	daily.repeat = nil
	spec, err := p.specFor(&daily)
	if err != nil {
		return nil, err
	}
	sched, err := p.cron.Parse(spec)
	if err != nil {
		return nil, err
	}
	s, ok := sched.(*cron.SpecSchedule)
	if !ok {
		return nil, fmt.Errorf("human: %q is a %T", spec, sched)
	}
	return everyDays{ph.repeat.n, s}, nil
}
