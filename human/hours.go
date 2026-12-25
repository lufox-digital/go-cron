// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strings"
)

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
		ts.hours = unique(append(ts.hours, more...))
		return err
	}
	return r.inEveryDay()
}

// inEveryDay reads the "in every day" that may follow hours, which is a choice
// of days.
func (r *reader) inEveryDay() error {
	start := r.pos
	if !r.take("in", wordEvery, unitDay) {
		return nil
	}
	return r.addClause(clauseDays, r.since(start))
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
		ts.hours = unique(append(ts.hours, h))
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
	ts.hours = unique(append(ts.hours, run.c.hour))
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
	if err := r.want("past", "each", unitHour); err != nil {
		return err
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
	bare   span // the words of lo, if it could be in the morning or in the evening
	full   bool // whether lo or hi is a time that only a 24-hour clock has, "22:00"

	loSeconds, hiSeconds bool // whether lo and hi name their seconds, "9:00:05 am"
}

// wraps reports whether cs runs past midnight.
func (cs clockSpan) wraps() bool { return cs.hi.hour < cs.lo.hour }

// isClock reports whether the word n on starts a clock time. The number in "3
// days before the last day" doesn't.
func (r *reader) isClock(n int) bool {
	w := r.next(n)
	return w == wordMidnight || w == wordNoon || clockPattern.MatchString(w) && !r.isBefore(n)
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
// an "and" that no range follows. A start that could be in the morning or in
// the evening is an error when it comes before the start in front of it, "9:00
// thru 11:59 and 1:00 thru 5:59", unless a time up to the end of its range is
// one that only a 24-hour clock has.
func (r *reader) rangesOf(isEnd func(n int) bool, end func() (clock, error)) ([]clockSpan, error) {
	var ranges []clockSpan
	full := false
	err := r.list(func() (bool, error) {
		if !isEnd(0) {
			return false, nil
		}
		cs, err := r.rangeOf(end)
		if err != nil {
			return false, err
		}
		full = full || cs.full
		if n := len(ranges); n > 0 && !full && cs.bare.n > 0 && cs.lo.hour < ranges[n-1].lo.hour {
			return false, r.bareError(cs.bare)
		}
		ranges = append(ranges, cs)
		return true, nil
	})
	return ranges, err
}

// rangeOf reads a range whose ends end reads. In one that runs past midnight,
// an end that could be in the morning or in the evening is an error: "9:00
// thru 5:59" could be nine to five, and "noon thru 5:59" an afternoon. Beside
// an end that only a 24-hour clock has, "22:00 thru 5:59" or "9:00 thru 0:59",
// there is no doubt.
func (r *reader) rangeOf(end func() (clock, error)) (clockSpan, error) {
	start := r.pos
	lo, err := end()
	if err != nil {
		return clockSpan{}, err
	}
	cs := clockSpan{lo: lo, bare: r.bareSince(start, lo), full: r.isFull(start, lo), loSeconds: r.hasSeconds(start)}
	if !r.takeThru() {
		return clockSpan{}, r.endError(start)
	}
	last := r.pos
	if cs.hi, err = end(); err != nil {
		return clockSpan{}, err
	}
	cs.at, cs.full = r.since(start), cs.full || r.isFull(last, cs.hi)
	cs.hiSeconds = r.hasSeconds(last)
	bare := cs.bare
	if bare.n == 0 {
		bare = r.bareSince(last, cs.hi)
	}
	if bare.n > 0 && cs.wraps() && !cs.full {
		return clockSpan{}, r.bareError(bare)
	}
	return cs, nil
}

// bareSince returns the words of c, those from start on, if it could be in the
// morning or in the evening: "9:00", but not "9 am", "noon" or "22:00".
func (r *reader) bareSince(start int, c clock) span {
	if !r.isDigits(start) || !c.isTwelve() {
		return span{}
	}
	return r.since(start)
}

// isFull reports whether c, whose words are those from start on, is a time that
// only a 24-hour clock has: "22:00" or "0:59", but not "midnight".
func (r *reader) isFull(start int, c clock) bool { return r.isDigits(start) && !c.isTwelve() }

// isDigits reports whether the time just read, from start on, is digits alone,
// "9:00" or "22:00". After a time with "am" or "pm" it reports false, which does no
// harm: clockWord rejects "9:00" there, so no time is left in doubt.
func (r *reader) isDigits(start int) bool {
	return !r.half && clockPattern.MatchString(r.words[start].low)
}

// hasSeconds reports whether the time at start names its seconds: "9:00:05".
func (r *reader) hasSeconds(start int) bool { return strings.Count(r.words[start].low, ":") == 2 }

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
// an end leave out its seconds: "at 5 seconds within every minute from 9 am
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

// fits reports whether c has the minute and second of want. named is whether c
// names its seconds.
func (e runEnds) fits(c, want clock, named bool) bool {
	return c.minute == want.minute && (c.second == want.second || e.loose && !named)
}

// hoursOf returns the hours of ranges whose ends are those of ends. A range
// with other ends has no cron spec.
func (r *reader) hoursOf(ranges []clockSpan, ends runEnds) ([]int, error) {
	var list []int
	for _, cs := range ranges {
		if !ends.fits(cs.lo, ends.first, cs.loSeconds) || !ends.fits(cs.hi, ends.last, cs.hiSeconds) {
			why := "its ends have to be the first and last runs in their hours"
			if ends == (runEnds{}) {
				why = "its ends have to be hours, such as \"9 am thru 5 pm\""
			}
			return nil, oneError(r.text, cs.at, ErrNoCronForm, "%q has no cron spec, because %s", r.at(cs.at), why)
		}
		r.markWrap(cs)
		list = append(list, hourSpan(cs.lo.hour, cs.hi.hour)...)
	}
	return unique(list), nil
}

// markWrap notes the words of cs if it is the first range of hours that runs
// past midnight.
func (r *reader) markWrap(cs clockSpan) {
	if cs.wraps() && r.wrap.n == 0 {
		r.wrap = cs.at
	}
}

// checkWrap returns an error if ph has a range that runs past the end of the
// day, the hour or the minute, and doesn't run in every one: a range of hours
// past midnight when ph names days, months or years, or one that checkValueWrap
// finds. A cron spec runs the hours after midnight on the days it names, not on
// the day after each of them, so "from 5 pm thru 9:59 am on Monday" could mean
// Monday night or the two ends of Monday.
func (ph *phrase) checkWrap() error {
	dates := ph.dom != "" || ph.month != "" || ph.dow != "" || ph.year != ""
	if !dates || ph.wrap.n == 0 {
		return ph.checkValueWrap(dates)
	}
	return oneError(ph.text, ph.wrap, ErrNoCronForm,
		"%q runs past midnight, which a cron spec can't carry into the next day when days, months or years are named; "+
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
			if !isKnown(r.next(0)) {
				return false, r.unexpected()
			}
			return false, nil // the list ends before "," or "and"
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
	return unique(list), nil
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
			return unique(list), nil
		}
		r.pos-- // the "the"
	}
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
	case r.take(wordMidnight):
		return clock{}, true, nil
	case r.take(wordNoon):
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
