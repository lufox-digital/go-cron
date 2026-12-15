// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// timeSet is a time given in parts, as descriptions give it: the seconds,
// minutes and hours it runs at. A nil list is every value.
type timeSet struct{ seconds, minutes, hours []int }

// mostValue is the most a second or a minute can be, and lastHour the last
// hour of the day.
const (
	mostValue = 59
	lastHour  = 23
)

// partUnits are the units that follow a number after "at" in a time in parts:
// "at 5 seconds", "at 15 minutes past the hour".
var partUnits = []string{unitSecond, unitSecond + "s", unitMinute, unitMinute + "s"}

// isTimeParts reports whether a time in parts comes next: "at minutes 0 and
// 30 past the hour", "at the top of every hour", "every second for minute
// 30". "every minute" alone is a repeat.
func (r *reader) isTimeParts() bool {
	if r.next(0) == wordEvery {
		return (r.next(1) == unitSecond || r.next(1) == unitMinute) && r.isPartJoin(2)
	}
	w := r.next(1)
	return r.next(0) == "at" && (w == "minutes" || w == "seconds" || w == wordThe && r.next(2) == "top" ||
		isNumber(w) && slices.Contains(partUnits, r.next(2)))
}

// isPartJoin reports whether the words n on join minutes or hours to "every
// second" or "every minute". "from Unix epoch" is an origin.
func (r *reader) isPartJoin(n int) bool {
	switch r.next(n) {
	case wordFor, wordWithin, "during":
		return true
	case wordFrom:
		return r.next(n+1) != "unix" && r.next(n+1) != "when"
	case "in":
		return r.next(n+1) == wordEvery && r.next(n+2) == unitHour
	case wordEvery:
		return isNumber(r.next(n+1)) && r.next(n+2) == unitHour+"s"
	}
	return false
}

// timeParts reads a time in parts, which isTimeParts found, and its note.
func (r *reader) timeParts() error {
	ts, top, err := r.innerParts()
	if err != nil {
		return err
	}
	if top {
		err = r.topHours(ts)
	} else {
		err = r.hourJoin(ts)
	}
	if err != nil {
		return err
	}
	r.phrase.times = ts
	return r.note()
}

// innerParts reads the seconds and minutes of a time in parts. It reports
// true if the hours follow "the top of" or "minutes past".
func (r *reader) innerParts() (*timeSet, bool, error) {
	ts := &timeSet{seconds: []int{0}}
	var top bool
	var err error
	switch {
	case r.take(wordEvery, unitSecond):
		ts.seconds = nil
		err = r.secondJoin(ts)
	case r.take(wordEvery, unitMinute):
	default:
		r.pos++ // "at"
		top, err = r.atParts(ts)
	}
	return ts, top, err
}

// topHours reads the hours after "the top of" or "minutes past": "the hour",
// "every hour", "every hour from 9 am thru 5 pm", "the 9 am hour", "the hours
// of midnight, 6 am, noon, and 6 pm in every day", "every 2 hours starting
// with the midnight hour".
func (r *reader) topHours(ts *timeSet) error {
	switch {
	case r.take(wordEvery, unitHour):
		return r.everyHourFrom(ts)
	case r.take(wordThe, unitHour):
		return nil
	case r.next(0) == wordThe:
		return r.namedHours(ts)
	case r.isStepWords():
		return r.stepJoin(ts)
	}
	return r.unexpected()
}

// hourJoin reads the hours after minutes or seconds, if there are any: "past
// the hour", "in every hour", "during the 9 am hour", "every 2 hours starting
// with the midnight hour", and after every minute, a range from the first run
// to the last: "from 9 am thru 5:59 pm".
func (r *reader) hourJoin(ts *timeSet) error {
	switch {
	case r.take("past", wordThe, unitHour):
	case r.take("during"):
		return r.namedHours(ts, "in")
	case r.take("in", wordEvery, unitHour):
		return r.everyHourFrom(ts, "during")
	case r.isStepWords():
		return r.stepJoin(ts)
	case ts.minutes == nil && r.next(0) == wordFrom && r.isClock(1):
		ranges, err := r.clockRanges()
		if err != nil {
			return err
		}
		ends := ts.ends()
		ends.loose = ts.seconds != nil // "from 9 am thru 5:59 pm" at 5 seconds
		ts.hours, err = r.hoursOf(ranges, ends)
		return err
	}
	return nil
}

// namedHours reads hours by name and the "in every day" that may follow them,
// or after one hour, a range: "the midnight hour and every hour from 6 pm
// thru 11 pm". join is the words in front of "every hour".
func (r *reader) namedHours(ts *timeSet, join ...string) error {
	var err error
	if ts.hours, err = r.hourNames(); err != nil {
		return err
	}
	if len(ts.hours) == 1 && r.take(slices.Concat([]string{wordAnd}, join, []string{wordEvery, unitHour})...) {
		more, err := r.hourRange()
		ts.hours = sortedHours(append(ts.hours, more...))
		return err
	}
	r.take("in", wordEvery, unitDay)
	return nil
}

// everyHourFrom reads the range after "every hour", if there is one: "from
// 9 am thru 5 pm". A part of one run in front of it, r.lead, is added to it;
// otherwise a last part of one hour may follow: "and at 11:30 pm", "and the
// 11 pm hour", or after "in every hour", "and during the 11 pm hour". join is
// the words in front of "the".
func (r *reader) everyHourFrom(ts *timeSet, join ...string) error {
	if r.next(0) != wordFrom || !r.isClock(1) {
		return nil
	}
	var err error
	if ts.hours, err = r.hourRange(); err != nil {
		return err
	}
	if lead := r.lead; lead != nil {
		r.lead = nil
		return r.addRun(ts, lead)
	}
	switch {
	case r.next(0) == wordAnd && r.next(1) == "at":
		r.pos++
		start := r.pos
		r.pos++
		c, err := r.clockOf("a time")
		if err != nil {
			return err
		}
		return r.addRun(ts, &runPart{c, r.since(start)})
	case r.take(slices.Concat([]string{wordAnd}, join, []string{wordThe})...):
		h, err := r.hourClock()
		if err == nil {
			err = r.want(unitHour)
		}
		ts.hours = sortedHours(append(ts.hours, h))
		return err
	}
	return nil
}

// runPart is a part of one run beside an hour range, "at 11:30 pm", and its
// words.
type runPart struct {
	c  clock
	at span
}

// addRun adds the hour of a part of one run to ts, whose minutes and seconds
// have to be the run's.
func (r *reader) addRun(ts *timeSet, run *runPart) error {
	if err := r.checkRun(ts, run); err != nil {
		return err
	}
	ts.hours = sortedHours(append(ts.hours, run.c.hour))
	return nil
}

// checkRun returns an error if the minutes and seconds of ts are not those
// of run.
func (r *reader) checkRun(ts *timeSet, run *runPart) error {
	minute := slices.Equal(ts.minutes, []int{run.c.minute})
	second := slices.Equal(ts.seconds, []int{run.c.second})
	if !minute || !second {
		var units []string
		if !minute {
			units = append(units, unitMinute+"s")
		}
		if !second {
			units = append(units, unitSecond+"s")
		}
		return oneError(r.text, run.at, ErrNoCronForm, "%q needs more than one schedule, because the %s differ",
			r.at(run.at), strings.Join(units, " and "))
	}
	return nil
}

// leadParts reads a time in parts after one time, which times read from start
// on, when the time is a part of one run in front of an hour range: "at 12:30
// am and at 30 minutes past every hour from 6 pm thru 11 pm".
func (r *reader) leadParts(start int) error {
	if len(r.clocks) != 1 || r.next(0) != wordAnd || r.next(1) != "at" {
		return nil
	}
	lead := &runPart{r.clocks[0], r.since(start)}
	r.pos++ // "and"
	if !r.isTimeParts() {
		r.pos--
		return nil
	}
	r.lead, r.clocks = lead, nil
	parts := r.pos
	if err := r.timeParts(); err != nil {
		return err
	}
	if r.lead != nil { // no range took it
		s := r.since(parts)
		return oneError(r.text, s, ErrMisplacedWord, "%q is a second %s", r.at(s), string(clauseTime))
	}
	return nil
}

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
	return clockSpan{c, c, r.since(start)}, nil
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

// isTheHour reports whether an hour by name, "the 9 am hour", starts n words
// on.
func (r *reader) isTheHour(n int) bool { return r.next(n) == wordThe && r.isClock(n+1) }

// theHour reads an hour by name, "the 9 am hour".
func (r *reader) theHour() (clock, error) {
	if err := r.want(wordThe); err != nil {
		return clock{}, err
	}
	h, err := r.hourClock()
	if err == nil {
		err = r.want(unitHour)
	}
	return clock{hour: h}, err
}

// span reads the span form, which opens with the first and last run of each
// range: "from 9 am thru 5:56 pm every day, at minutes 0, 7, 14, … 56 past
// each hour".
func (r *reader) span() error {
	ranges, err := r.clockRanges()
	if err != nil {
		return err
	}
	if start := r.pos; r.take(wordEvery, unitDay) {
		if err := r.addClause(clauseDays, r.since(start)); err != nil {
			return err
		}
	}
	if err := r.want(","); err != nil {
		return err
	}
	if !r.isTimeParts() {
		return r.unexpected()
	}
	ts, top, err := r.innerParts()
	if err != nil {
		return err
	}
	if top { // one minute, which "every hour" takes
		return r.unexpected()
	}
	for _, w := range []string{"past", "each", unitHour} {
		if err := r.want(w); err != nil {
			return err
		}
	}
	if ts.hours, err = r.hoursOf(ranges, ts.ends()); err != nil {
		return err
	}
	r.phrase.times = ts
	return r.note()
}

// clockSpan is a range of clock times, "9 am thru 5 pm", and its words.
type clockSpan struct {
	lo, hi clock
	at     span
}

// isClock reports whether the word n on starts a clock time.
func (r *reader) isClock(n int) bool {
	w := r.next(n)
	return w == "midnight" || w == "noon" || clockPattern.MatchString(w)
}

// clockRanges reads "from" and the ranges of clock times after it: "from 9
// am thru 5 pm", "from midnight thru 5 am and 8 pm thru 11 pm".
func (r *reader) clockRanges() ([]clockSpan, error) {
	if err := r.want(wordFrom); err != nil {
		return nil, err
	}
	return r.rangesOf(r.isClock, r.clockTime)
}

// clockTime reads a clock time: "9 am", "17:30", "midnight" or "noon".
func (r *reader) clockTime() (clock, error) { return r.clockOf("a time") }

// rangesOf reads a list of ranges, each from where isEnd finds an end, whose
// ends end reads: "9 am thru 5 pm and 8 pm thru 11 pm". The list stops before
// an "and" that no range follows.
func (r *reader) rangesOf(isEnd func(n int) bool, end func() (clock, error)) ([]clockSpan, error) {
	var ranges []clockSpan
	err := r.list(func() (bool, error) {
		if !isEnd(0) {
			return false, nil
		}
		start := r.pos
		lo, err := end()
		if err != nil {
			return false, err
		}
		if !r.takeThru() {
			return false, r.endError(start)
		}
		hi, err := end()
		if err != nil {
			return false, err
		}
		ranges = append(ranges, clockSpan{lo, hi, r.since(start)})
		return true, nil
	})
	return ranges, err
}

// endError returns the error for a range, from start on, that has no "thru"
// after its first end. At the end of the text, the range is cut short.
func (r *reader) endError(start int) error {
	if r.pos < len(r.words) {
		return r.unexpected()
	}
	s := r.since(start)
	return oneError(r.text, s, ErrMissingWord, "%q needs \"thru\" and the end of its range", r.at(s))
}

// hourRange reads a range of hours after "every hour": "from 9 am thru 5 pm",
// "from midnight thru 5 am and 8 pm thru 11 pm". "from 5 pm thru 9 am" wraps.
func (r *reader) hourRange() ([]int, error) {
	ranges, err := r.clockRanges()
	if err != nil {
		return nil, err
	}
	return r.hoursOf(ranges, runEnds{})
}

// runEnds are the minute and second of the ends of an hour range: of the
// first and the last run in an hour, or for a range of hours, 0. loose lets
// an end's second be 0 as well: "at 5 seconds within every minute from 9 am
// thru 5:59 pm".
type runEnds struct {
	first, last clock
	loose       bool
}

// ends returns the first and last run in an hour of ts.
func (ts *timeSet) ends() runEnds {
	var e runEnds
	e.first.minute, e.last.minute = firstLast(ts.minutes)
	e.first.second, e.last.second = firstLast(ts.seconds)
	return e
}

// firstLast returns the first and last value of list, or of every value for
// nil.
func firstLast(list []int) (first, last int) {
	if list == nil {
		return 0, mostValue
	}
	return list[0], list[len(list)-1]
}

// fits reports whether c has the minute and second of want.
func (e runEnds) fits(c, want clock) bool {
	return c.minute == want.minute && (c.second == want.second || e.loose && c.second == 0)
}

// hoursOf returns the hours of ranges whose ends are those of ends. A range
// with other ends has no cron spec.
func (r *reader) hoursOf(ranges []clockSpan, ends runEnds) ([]int, error) {
	var list []int
	for _, cs := range ranges {
		if !ends.fits(cs.lo, ends.first) || !ends.fits(cs.hi, ends.last) {
			why := "its ends have to be the first and last runs in their hours"
			if ends == (runEnds{}) {
				why = "its ends have to be hours, such as \"9 am thru 5 pm\""
			}
			return nil, oneError(r.text, cs.at, ErrNoCronForm, "%q has no cron spec, because %s", r.at(cs.at), why)
		}
		r.markWrap(cs)
		list = append(list, hourSpan(cs.lo.hour, cs.hi.hour)...)
	}
	return sortedHours(list), nil
}

// markWrap notes the words of cs if it is the first range of hours that runs
// past midnight.
func (r *reader) markWrap(cs clockSpan) {
	if cs.hi.hour < cs.lo.hour && r.wrap.n == 0 {
		r.wrap = cs.at
	}
}

// checkWrap returns an error if ph has a range of hours past midnight and
// names days or months. A cron spec runs the hours after midnight on the days
// it names, not on the day after each of them, so "from 5 pm thru 9:59 am on
// Monday" could mean Monday night or the two ends of Monday.
func (ph *phrase) checkWrap() error {
	if ph.wrap.n == 0 || ph.dom == "" && ph.month == "" && ph.dow == "" {
		return nil
	}
	return oneError(ph.text, ph.wrap, ErrNoCronForm,
		"%q runs past midnight, which a cron spec can't carry into the next day when days or months are named; "+
			"write the hours after midnight and the hours before it as two ranges", ph.at(ph.wrap))
}

// hourSpan returns the hours from lo thru hi, past midnight if hi is before
// lo.
func hourSpan(lo, hi int) []int {
	if lo <= hi {
		return numbers(lo, hi)
	}
	return append(numbers(0, hi), numbers(lo, lastHour)...)
}

// hourNames reads hours by name: "the 9 am hour", "the 9 am hour and the 5 pm
// hour", "the hours of midnight, 6 am, noon, and 6 pm".
func (r *reader) hourNames() ([]int, error) {
	if !r.take(wordThe, "hours", "of") {
		return r.hourPair()
	}
	start := r.pos
	var list []int
	err := r.list(func() (bool, error) {
		if !r.isClock(0) {
			if r.words[r.pos-1].low == "," || !isKnown(r.next(0)) {
				return false, r.unexpected()
			}
			return false, nil // the list ends before "and"
		}
		h, err := r.hourClock()
		list = append(list, h)
		return err == nil, err
	})
	if err != nil {
		return nil, err
	}
	if len(list) < 3 {
		s := r.since(start)
		return nil, oneError(r.text, s, ErrMisplacedWord,
			"%q is too few hours for \"the hours of\": one or two read \"the 9 am hour and the 5 pm hour\"", r.at(s))
	}
	return sortedHours(list), nil
}

// hourPair reads one or two hours that each have "the" and "hour": "the 9 am
// hour and the 5 pm hour".
func (r *reader) hourPair() ([]int, error) {
	list := make([]int, 0, 2)
	for {
		c, err := r.theHour()
		if err != nil {
			return nil, err
		}
		list = append(list, c.hour)
		if len(list) == 2 || !r.take("and", wordThe) {
			return sortedHours(list), nil
		}
		r.pos-- // the "the"
	}
}

// sortedHours returns list sorted, each hour once.
func sortedHours(list []int) []int {
	slices.Sort(list)
	return slices.Compact(list)
}

// hourClock reads the clock of an hour by name: "9 am", "midnight", "noon".
// An hour has no minutes, and its name has "am" or "pm".
func (r *reader) hourClock() (int, error) {
	start := r.pos
	c, named, err := r.clockWord("an hour")
	if err != nil {
		return c.hour, err
	}
	s := r.since(start)
	switch {
	case c.minute != 0 || c.second != 0:
		err = oneError(r.text, s, ErrTimeInvalid, "%q is not an hour", r.at(s))
	case !named:
		err = oneError(r.text, s, ErrTimeInvalid, "%q needs \"am\" or \"pm\" to name an hour, as in \"the 5 pm hour\"", r.at(s))
	}
	return c.hour, err
}

// clockOf reads a clock time: "9 am", "17:30", "midnight" or "noon". what
// names it in the error for one that is not.
func (r *reader) clockOf(what string) (clock, error) {
	c, _, err := r.clockWord(what)
	return c, err
}

// clockWord is clockOf, and reports whether the time is "midnight", "noon" or
// has "am" or "pm". A time without them that could be in the morning or in
// the evening, "9:00", is an error beside a time with them, as it is after
// "at".
func (r *reader) clockWord(what string) (clock, bool, error) {
	switch {
	case r.take("midnight"):
		return clock{}, true, nil
	case r.take("noon"):
		return clock{hour: 12}, true, nil
	case !clockPattern.MatchString(r.next(0)):
		return clock{}, false, r.unexpected()
	}
	c, s, half, err := r.clockAt(what)
	if err != nil {
		return clock{}, false, err
	}
	r.noteHalf(c, s, half)
	if r.half && r.bare.n > 0 {
		return clock{}, false, r.bareError(r.bare)
	}
	return c, half, nil
}

// atParts reads what follows "at" in a time in parts. It reports true if the
// hours follow "the top of" or "minutes past": "at the top of", "at 15
// minutes past", "at 5 seconds past the top of".
func (r *reader) atParts(ts *timeSet) (bool, error) {
	var err error
	switch {
	case r.take("the", "top", "of"):
		ts.minutes = []int{0}
		return true, nil
	case r.take("minutes"):
		ts.minutes, err = r.values(unitMinute, mostValue)
		return false, err
	case r.take("seconds"):
		if ts.seconds, err = r.values(unitSecond, mostValue); err != nil {
			return false, err
		}
	default: // a number and its unit
		unit, _ := unitName(r.next(1))
		n, err := r.value(unit, mostValue, r.pos-1)
		if err != nil {
			return false, err
		}
		r.pos++
		if unit == unitMinute {
			ts.minutes = []int{n}
			return true, r.want("past")
		}
		ts.seconds = []int{n}
	}
	if r.take("past", "the", "top", "of") {
		ts.minutes = []int{0}
		return true, nil
	}
	return false, r.minuteJoin(ts)
}

// want moves past word, or returns the error for what comes instead.
func (r *reader) want(word string) error {
	if !r.take(word) {
		return r.unexpected()
	}
	return nil
}

// minuteJoin reads the minutes after the seconds: "within a minute", "within
// minute 30", "within minutes 0 and 30".
func (r *reader) minuteJoin(ts *timeSet) error {
	if err := r.want(wordWithin); err != nil {
		return err
	}
	if r.take("a", unitMinute) || r.take(wordEvery, unitMinute) {
		ts.minutes = nil
		return nil
	}
	return r.minuteValues(ts)
}

// secondJoin reads the minutes after "every second", if there are any: "for
// minute 30", "for minutes 0 and 30".
func (r *reader) secondJoin(ts *timeSet) error {
	switch r.next(0) {
	case wordFor:
		r.pos++
		return r.minuteValues(ts)
	case wordWithin:
		return r.minuteJoin(ts)
	}
	return nil
}

// minuteValues reads "minute 30" or "minutes 0 and 30".
func (r *reader) minuteValues(ts *timeSet) error {
	var err error
	switch {
	case r.take(unitMinute):
		var n int
		n, err = r.value(unitMinute, mostValue, r.pos-1)
		ts.minutes = []int{n}
	case r.take("minutes"):
		ts.minutes, err = r.values(unitMinute, mostValue)
	default:
		err = r.unexpected()
	}
	return err
}

// value reads a number from 0 to most, a value of unit. after is the place of
// the word before it, which an error for a missing number points at.
func (r *reader) value(unit string, most, after int) (int, error) {
	w := r.next(0)
	if !isNumber(w) {
		if w == "" || !isKnown(w) {
			return 0, r.unexpected()
		}
		s := r.words[after].at
		return 0, oneError(r.text, s, ErrMissingWord, "a number is missing after %q", r.at(s))
	}
	n := number(w)
	r.pos++
	if n > most {
		return 0, &cron.ParseErrors{limitError(r.text, r.words[r.pos-1].at, unit, 0, most)}
	}
	return n, nil
}

// values reads a list of values of unit, from 0 to most: "0 and 30", "0 thru
// 10 and 50 thru 59", "50 thru 10", which wraps, or "0, 7, 14, … 56".
func (r *reader) values(unit string, most int) ([]int, error) {
	l := &valueList{r: r, unit: unit, most: most, start: r.pos}
	if err := r.list(l.item); err != nil {
		return nil, err
	}
	var list []int
	for _, run := range l.runs {
		lo, hi := run[0], run[1]
		if lo > hi {
			list = append(list, numbers(0, hi)...)
			hi = most
		}
		list = append(list, numbers(lo, hi)...)
	}
	return unique(list), nil
}

// numbers returns the numbers from lo to hi.
func numbers(lo, hi int) []int {
	list := make([]int, 0, hi-lo+1)
	for n := lo; n <= hi; n++ {
		list = append(list, n)
	}
	return list
}

// valueList is a list of values that values reads.
type valueList struct {
	r     *reader
	unit  string
	most  int
	start int      // the place of the first word
	runs  [][2]int // the first and last value of each item
	ended bool     // by an ellipsis, which is the last item
}

// isEllipsis reports whether a word is an ellipsis.
func isEllipsis(low string) bool { return low == "…" || low == "..." }

// item reads an item of the list.
func (l *valueList) item() (bool, error) {
	r := l.r
	switch {
	case l.ended:
		return false, nil
	case isEllipsis(r.next(0)):
		r.pos++
		return true, l.ellipsis()
	case !isNumber(r.next(0)) && len(l.runs) > 0:
		return false, nil // the list ends
	}
	lo, err := r.value(l.unit, l.most, r.pos-1)
	if err != nil {
		return false, err
	}
	hi := lo
	if r.takeThru() {
		if hi, err = r.value(l.unit, l.most, r.pos-1); err != nil {
			return false, err
		}
	}
	l.runs = append(l.runs, [2]int{lo, hi})
	return true, nil
}

// ellipsis reads the last value after an ellipsis, and adds the values that
// the step before it gives up to it.
func (l *valueList) ellipsis() error {
	r := l.r
	last, err := r.value(l.unit, l.most, r.pos-1)
	if err != nil {
		return err
	}
	l.ended = true
	step, ok := runStep(l.runs)
	from := 0
	if ok {
		from = l.runs[len(l.runs)-1][0]
	}
	if !ok || last <= from || (last-from)%step != 0 {
		s := r.since(l.start)
		return oneError(r.text, s, ErrMisplacedWord,
			"%q is not a step: the values before the ellipsis have to be evenly apart, rising to the last", r.at(s))
	}
	for n := from + step; n <= last; n += step {
		l.runs = append(l.runs, [2]int{n, n})
	}
	return nil
}

// runStep returns the step between runs that are single values, at least two,
// rising evenly. It reports false if they are not.
func runStep(runs [][2]int) (int, bool) {
	if len(runs) < 2 {
		return 0, false
	}
	step := runs[1][0] - runs[0][0]
	for i, run := range runs {
		if run[0] != run[1] || i > 0 && run[0]-runs[i-1][0] != step {
			return 0, false
		}
	}
	return step, step > 0
}

// note reads the note after a time in parts, if there is one: "(every 7
// minutes, starting over each hour)". Each interval in it has to be the step
// of the list of its unit.
func (r *reader) note() error {
	if !r.take("(") {
		return nil
	}
	r.noted = true
	for {
		if err := r.interval(); err != nil {
			return err
		}
		if r.take(")") {
			return nil
		}
		if err := r.want(";"); err != nil {
			return err
		}
	}
}

// interval reads an interval of a note, "every 7 minutes", and checks it.
func (r *reader) interval() error {
	start := r.pos
	if err := r.want(wordEvery); err != nil {
		return err
	}
	step := 1
	if w := r.next(0); isNumber(w) {
		step = number(w)
		r.pos++
	}
	unit, _ := unitName(r.next(0))
	list, ok := r.phrase.times.list(unit)
	if !ok {
		return r.unexpected()
	}
	r.pos++
	if r.take(",", wordStarting, "over", "each") {
		if whole, _ := unitName(r.next(0)); whole != wholes[unit].unit {
			return r.unexpected()
		}
		r.pos++
	}
	if !isStep(list, step) {
		s := r.since(start)
		return oneError(r.text, s, ErrNoteMismatch, "%q does not match the %ss of the schedule", r.at(s), unit)
	}
	return nil
}

// list returns the list of a unit, and reports false for a unit it doesn't
// have.
func (ts *timeSet) list(unit string) ([]int, bool) {
	switch unit {
	case unitSecond:
		return ts.seconds, true
	case unitMinute:
		return ts.minutes, true
	case unitHour:
		return ts.hours, true
	}
	return nil, false
}

// isStep reports whether list rises by step from its first value. Every value
// rises by 1.
func isStep(list []int, step int) bool {
	if list == nil {
		return step == 1
	}
	if len(list) < 2 {
		return false
	}
	for i := 1; i < len(list); i++ {
		if list[i]-list[i-1] != step {
			return false
		}
	}
	return true
}

// fields returns the second, minute and hour fields of a cron spec for ts.
func (ts *timeSet) fields() (second, minute, hour string) {
	return fieldOf(ts.seconds, mostValue), fieldOf(ts.minutes, mostValue), fieldOf(ts.hours, lastHour)
}

// fieldOf returns list, values from 0 to most, as a cron field: "*" for nil,
// a step for three or more values evenly apart ("*/15", "10-40/10"), and
// otherwise runs of three or more as ranges ("0-10,15,30").
func fieldOf(list []int, most int) string {
	if list == nil {
		return "*"
	}
	if step, ok := listStep(list); ok {
		lo, hi := list[0], list[len(list)-1]
		if lo == 0 && hi+step > most {
			return "*/" + strconv.Itoa(step)
		}
		return strconv.Itoa(lo) + "-" + strconv.Itoa(hi) + "/" + strconv.Itoa(step)
	}
	var items []string
	for i := 0; i < len(list); {
		j := i
		for j+1 < len(list) && list[j+1] == list[j]+1 {
			j++
		}
		if j-i < 2 {
			j = i
			items = append(items, strconv.Itoa(list[i]))
		} else {
			items = append(items, strconv.Itoa(list[i])+"-"+strconv.Itoa(list[j]))
		}
		i = j + 1
	}
	return strings.Join(items, ",")
}

// listStep returns the step of three or more values that rise evenly by more
// than 1.
func listStep(list []int) (int, bool) {
	if len(list) < 3 {
		return 0, false
	}
	step := list[1] - list[0]
	return step, step > 1 && isStep(list, step)
}
