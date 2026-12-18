// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// checkDSTWarnings warns about the runs that a daylight-saving change moves,
// drops, merges or repeats, on the change days in the spec's zone in the 12
// months from now (describeNow), so that a warning names the next change a
// run meets, also in December or for a spec limited to next year.
// A spec without a zone is read in sched, the zone given with
// WithSchedulerLocation; without either there is no warning, nor for a
// schedule other than a SpecSchedule, such as an interval. The warnings come
// from the code that runs the schedule: Next for a gap, and the scheduler's
// fall-back guard for a repeated stretch.
func (r *SpecAnalysis) checkDSTWarnings(sched *time.Location) {
	s, ok := r.Schedule.(*SpecSchedule)
	if !ok {
		return
	}
	loc := s.Location
	if loc == nil || loc == time.Local {
		loc = sched
	}
	if loc == nil {
		return
	}
	now := describeNow().In(loc)
	for _, shift := range zoneYearOver(loc, now.Year(), now, now.AddDate(1, 0, 0)).shifts {
		var w string
		if gap := gapLength(shift.at, loc); gap > 0 {
			w = gapWarning(s, shift.at, loc, gap)
		} else {
			w = repeatWarning(s, shift.at, loc, -gap)
		}
		if w != "" {
			r.Warnings = append(r.Warnings, w)
		}
	}
}

// gapWarning describes the run of s for the spring-forward gap of length gap
// that opens at tr in loc, or returns "" when the gap skips no time of s.
func gapWarning(s *SpecSchedule, tr time.Time, loc *time.Location, gap time.Duration) string {
	tr = tr.In(loc) // Next reads a spec without a zone in its argument's zone
	run, ok := s.gapRun(tr, loc)
	if !ok {
		return ""
	}
	_, before := tr.Add(-time.Nanosecond).In(loc).Zone()
	start := tr.UTC().Add(time.Duration(before) * time.Second) // the skipped wall clock
	var skipped []time.Time
	for w := start; w.Before(start.Add(gap)); w = w.Truncate(time.Minute).Add(time.Minute) {
		if !s.matchesMinute(w) {
			continue
		}
		for sec := w; sec.Minute() == w.Minute() && sec.Before(start.Add(gap)); sec = sec.Add(time.Second) {
			if fieldMatches(sec.Second(), s.Second) {
				skipped = append(skipped, sec)
			}
		}
	}
	head := fmt.Sprintf("on %s the clock skips %s to %s in %s: ", start.Format(time.DateOnly),
		wallText(start), wallText(start.Add(gap)), loc)
	times, one := wallList(skipped)
	switch {
	case !firesAt(s, run): // DSTSkip
		return head + times + verb(one, " does not run", " do not run")
	case s.matchesWall(run.UTC().Add(time.Duration(before)*time.Second + gap)):
		return head + times + verb(one, " does not run", " do not run") + "; " + wallText(run.In(loc)) + " runs as usual"
	case one:
		return head + times + " runs at " + wallText(run.In(loc))
	}
	return head + times + " run once, at " + wallText(run.In(loc))
}

// repeatWarning describes the runs of s in the stretch of length repeated
// that the clock repeats at the fall-back transition tr in loc, or returns ""
// when s has no time in it.
func repeatWarning(s *SpecSchedule, tr time.Time, loc *time.Location, repeated time.Duration) string {
	tr = tr.In(loc) // Next reads a spec without a zone in its argument's zone
	both, once := repeatRuns(s, tr, loc, repeated)
	if len(both) == 0 && len(once) == 0 {
		return ""
	}
	var parts []string
	if len(both) > 0 {
		times, one := wallList(both)
		parts = append(parts, times+verb(one, " runs", " run")+" in both copies")
	}
	if len(once) > 0 {
		times, one := wallList(once)
		parts = append(parts, times+verb(one, " runs once", " run once each")+", in the first copy")
	}
	_, after := tr.Zone()
	start := tr.UTC().Add(time.Duration(after) * time.Second) // the repeated wall clock
	return fmt.Sprintf("on %s the clock repeats %s to %s in %s: %s", start.Format(time.DateOnly),
		wallText(start), wallText(start.Add(repeated)), loc, strings.Join(parts, "; "))
}

// repeatRuns returns the wall-clock times of s in the stretch that the clock
// repeats at tr that run in both copies, and those that run in the first
// copy only. It walks the runs as the scheduler takes them, through
// scheduleNext and its fall-back guard, which skips only times that ran in
// the first copy.
func repeatRuns(s *SpecSchedule, tr time.Time, loc *time.Location, repeated time.Duration) (both, once []time.Time) {
	end := tr.Add(repeated)
	next := s.Next(tr.Add(-repeated - time.Second))
	if next.IsZero() || !next.Before(end) {
		return nil, nil
	}
	c := &Cron{location: loc, logger: DiscardLogger}
	e := &Entry{Schedule: s, Next: next}
	_, after := tr.Zone()
	wall := func(t time.Time) time.Time { return t.UTC().Add(time.Duration(after) * time.Second) }
	var first []time.Time
	again := map[time.Time]bool{}
	for range 2*int(repeated/time.Second) + 1 { // at most one run a second
		if e.Next.IsZero() || !e.Next.Before(end) {
			break
		}
		run := e.Next
		if run.Before(tr) {
			first = append(first, wall(run.Add(repeated)))
		} else {
			again[wall(run)] = true
		}
		e.Prev = run
		c.scheduleNext(e, run)
	}
	for _, w := range first {
		if again[w] {
			both = append(both, w)
		} else {
			once = append(once, w)
		}
	}
	return both, once
}

// wallText writes the clock reading of t on the 12-hour clock.
func wallText(t time.Time) string {
	h, m, s := t.Clock()
	return clockTime(uint(h), uint(m), uint(s))
}

// wallList writes up to four clock readings, "2 am, 2:15 am, 2:30 am, and
// 2:45 am", or the first three and how many more, and reports whether it
// names one.
func wallList(ts []time.Time) (string, bool) {
	names := make([]string, 0, 4)
	for i, t := range ts {
		if i == 3 && len(ts) > 4 {
			names = append(names, strconv.Itoa(len(ts)-3)+" more")
			break
		}
		names = append(names, wallText(t))
	}
	switch len(names) {
	case 1:
		return names[0], true
	case 2:
		return names[0] + " and " + names[1], false
	}
	return strings.Join(names[:len(names)-1], ", ") + ", and " + names[len(names)-1], false
}

// verb returns single for one time and plural for several.
func verb(one bool, single, plural string) string {
	if one {
		return single
	}
	return plural
}
