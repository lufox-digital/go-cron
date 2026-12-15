// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
)

// isStepWords reports whether "every N hours" comes next.
func (r *reader) isStepWords() bool {
	return r.next(0) == wordEvery && isNumber(r.next(1)) && r.next(2) == unitHour+"s"
}

// isHourStep reports whether an hour step on its own comes next: "every 2
// hours starting at 12:30 am", "every 2 hours from 9 am thru 11 pm", "every 2
// hours at midnight and from 4 am thru 10 pm", or a step of one hour over
// ranges, "every hour from 9 am thru 5 pm". "every 2 hours" alone is a
// repeat, and "from Unix epoch" its origin.
func (r *reader) isHourStep() bool {
	if r.next(0) == wordEvery && r.next(1) == unitHour {
		return r.next(2) == wordFrom && r.isClock(3)
	}
	if !r.isStepWords() {
		return false
	}
	switch r.next(3) {
	case wordStarting:
		return r.next(4) == "at" || r.next(4) == wordWith
	case wordFrom:
		return r.next(4) == wordThe || r.isClock(4)
	case "at":
		return r.isRunLead(4)
	}
	return false
}

// isRunLead reports whether a part of one run in front of a range starts n
// words on: "at midnight and from 4 am thru 10 pm".
func (r *reader) isRunLead(n int) bool {
	mark, half, bare := r.pos, r.half, r.bare
	defer func() { r.pos, r.half, r.bare = mark, half, bare }()
	r.pos += n
	_, err := r.clockTime()
	return err == nil && r.next(0) == wordAnd && r.next(1) == wordFrom
}

// stepForm is how an hour step names its hours: on its own, by clock times,
// "from 9:15 am thru 11:15 pm"; after minutes or seconds, by hour, "from the
// 1 am hour thru the 10 pm hour".
type stepForm struct {
	start, one string                // after "starting", and in front of a part of one run
	isEnd      func(n int) bool      // whether a clock time or an hour starts n words on
	end        func() (clock, error) // reads one
}

// clockForm returns the form of an hour step on its own.
func (r *reader) clockForm() stepForm { return stepForm{"at", "at", r.isClock, r.clockTime} }

// hourForm returns the form of an hour step after minutes or seconds.
func (r *reader) hourForm() stepForm { return stepForm{wordWith, "during", r.isTheHour, r.theHour} }

// hourStep is an hour step as it is read: every n hours from a start over the
// whole day, or over ranges, with parts of one run beside them.
type hourStep struct {
	n      int
	start  int // the place of "every"
	whole  bool
	ranges []clockSpan // for whole, the start alone
	runs   []clockSpan // lo and hi are the run
}

// stepTime reads an hour step on its own, which isHourStep found, with the
// minute and second of its clock times: "every 2 hours from 9:15 am thru
// 11:15 pm". Hours by name need minutes in front of them.
func (r *reader) stepTime() error {
	if w := r.next(4); r.isStepWords() && (w == wordWith || w == wordThe) {
		start := r.pos
		r.pos += 3
		s := r.since(start)
		return oneError(r.text, s, ErrMissingWord,
			"%q needs minutes in front of it to name hours, as in \"at the top of %[1]s\"", r.at(s))
	}
	st, err := r.readStep(r.clockForm())
	if err != nil {
		return err
	}
	ts, err := r.stepRun(st)
	if err != nil {
		return err
	}
	if ts.hours, err = r.stepHours(st); err != nil {
		return err
	}
	r.take("in", wordEvery, unitDay)
	r.phrase.times = ts
	return r.note()
}

// stepJoin reads an hour step after minutes or seconds, which names its hours:
// "every 2 hours starting with the midnight hour", "every 3 hours from the
// 1 am hour thru the 10 pm hour", "every 2 hours during the midnight hour and
// from the 4 am hour thru the 10 pm hour".
func (r *reader) stepJoin(ts *timeSet) error {
	st, err := r.readStep(r.hourForm())
	if err != nil {
		return err
	}
	if ts.hours, err = r.stepHours(st); err != nil {
		return err
	}
	r.take("in", wordEvery, unitDay)
	return nil
}

// readStep reads an hour step in form f: "every 2 hours" and a start,
// "starting at 12:30 am", or ranges, "from midnight thru 10 am and 8 pm thru
// 10 pm", with a part of one run in front of them or behind them: "at
// midnight and from 4 am thru 10 pm", "from midnight thru 10 am and at 10 pm".
func (r *reader) readStep(f stepForm) (*hourStep, error) {
	st := &hourStep{start: r.pos}
	var err error
	if st.n, err = r.stepSize(); err != nil {
		return nil, err
	}
	if r.take(wordStarting, f.start) {
		p, err := r.onePart(f, r.pos-2)
		st.whole, st.ranges = true, []clockSpan{p}
		return st, err
	}
	if r.take(f.one) {
		p, err := r.onePart(f, r.pos-1)
		if err == nil {
			err = r.want(wordAnd)
		}
		if err != nil {
			return nil, err
		}
		st.runs = append(st.runs, p)
	}
	if err := r.want(wordFrom); err != nil {
		return nil, err
	}
	if st.ranges, err = r.rangesOf(f.isEnd, f.end); err != nil {
		return nil, err
	}
	if len(st.runs) == 0 && r.take(wordAnd, f.one) {
		p, err := r.onePart(f, r.pos-1)
		st.runs = append(st.runs, p)
		return st, err
	}
	return st, nil
}

// stepSize reads "every N hours", which isStepWords found, and returns N,
// from 1 to 23, or "every hour", a step of 1.
func (r *reader) stepSize() (int, error) {
	if r.take(wordEvery, unitHour) {
		return 1, nil
	}
	at := r.words[r.pos+1].at
	n := number(r.next(1))
	r.pos += 3
	return n, r.checkAmount(n, at, lastHour)
}

// onePart reads a clock time or an hour in form f, a start or a part of one
// run, whose words are from start on.
func (r *reader) onePart(f stepForm, start int) (clockSpan, error) {
	c, err := f.end()
	if err != nil {
		return clockSpan{}, err
	}
	return clockSpan{lo: c, hi: c, at: r.since(start)}, nil
}

// stepRun returns the minute and second of an hour step on its own, which
// each of its clock times has to have.
func (r *reader) stepRun(st *hourStep) (*timeSet, error) {
	first := st.ranges[0].lo
	ts := &timeSet{seconds: []int{first.second}, minutes: []int{first.minute}}
	for _, p := range slices.Concat(st.ranges, st.runs) {
		for _, c := range []clock{p.lo, p.hi} {
			if err := r.checkRun(ts, &runPart{c, p.at}); err != nil {
				return nil, err
			}
		}
	}
	return ts, nil
}

// stepHours returns the hours of st. The end of a range has to be a run of
// the step from its start.
func (r *reader) stepHours(st *hourStep) ([]int, error) {
	if st.whole {
		return r.wholeStep(st)
	}
	var list []int
	for _, p := range st.ranges {
		r.markWrap(p)
		hours, ok := stepSpan(p.lo.hour, p.hi.hour, st.n)
		if !ok {
			return nil, oneError(r.text, p.at, ErrNoCronForm,
				"%q has no cron spec, because its end is not a run of every %d hours from its start", r.at(p.at), st.n)
		}
		list = append(list, hours...)
	}
	for _, p := range st.runs {
		list = append(list, p.lo.hour)
	}
	return sortedHours(list), nil
}

// wholeStep returns the hours of a step over the whole day from its start,
// whose runs have to stay the step apart over midnight, as a cron spec starts
// them again each day.
func (r *reader) wholeStep(st *hourStep) ([]int, error) {
	first := st.ranges[0].lo.hour
	last := first + (lastHour-first)/st.n*st.n
	if last-first+st.n != wholes[unitHour].size {
		s := r.since(st.start)
		return nil, oneError(r.text, s, ErrNoCronForm,
			"%q has no cron spec, because its runs are not %d hours apart over midnight; name its last run: \"from … thru …\"",
			r.at(s), st.n)
	}
	hours, _ := stepSpan(first, last, st.n)
	return hours, nil
}

// stepSpan returns the hours of every n hours from lo thru hi, past midnight
// if hi is before lo. It reports false if hi is not one of them.
func stepSpan(lo, hi, n int) ([]int, bool) {
	day := wholes[unitHour].size
	gap := (hi - lo + day) % day
	if gap%n != 0 {
		return nil, false
	}
	list := make([]int, 0, gap/n+1)
	for h := 0; h <= gap; h += n {
		list = append(list, (lo+h)%day)
	}
	return list, true
}
