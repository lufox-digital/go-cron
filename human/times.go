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
// of midnight, 6 am, noon, and 6 pm in every day".
func (r *reader) topHours(ts *timeSet) error {
	switch {
	case r.take(wordEvery, unitHour):
		return r.everyHourFrom(ts)
	case r.take(wordThe, unitHour):
		return nil
	case r.next(0) == wordThe:
		return r.namedHours(ts)
	}
	return r.unexpected()
}

// hourJoin reads the hours after minutes or seconds, if there are any: "past
// the hour", "in every hour", "during the 9 am hour", and after every minute,
// a range from the first run to the last: "from 9 am thru 5:59 pm".
func (r *reader) hourJoin(ts *timeSet) error {
	switch {
	case r.take("past", wordThe, unitHour):
	case r.take("during"):
		return r.namedHours(ts, "in")
	case r.take("in", wordEvery, unitHour):
		return r.everyHourFrom(ts, "during")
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
	ts.hours = sortedHours(append(ts.hours, run.c.hour))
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
// am thru 5 pm", "from midnight thru 5 am and 8 pm thru 11 pm". The list
// stops before an "and" that no range follows.
func (r *reader) clockRanges() ([]clockSpan, error) {
	if err := r.want(wordFrom); err != nil {
		return nil, err
	}
	var ranges []clockSpan
	err := r.list(func() (bool, error) {
		if !r.isClock(0) {
			return false, nil
		}
		start := r.pos
		lo, err := r.clockOf("a time")
		if err != nil {
			return false, err
		}
		if r.takeAny("thru", "through", "to") == "" {
			return false, r.unexpected()
		}
		hi, err := r.clockOf("a time")
		if err != nil {
			return false, err
		}
		ranges = append(ranges, clockSpan{lo, hi, r.since(start)})
		return true, nil
	})
	return ranges, err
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
		list = append(list, hourSpan(cs.lo.hour, cs.hi.hour)...)
	}
	return sortedHours(list), nil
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
		if err := r.want(wordThe); err != nil {
			return nil, err
		}
		h, err := r.hourClock()
		if err != nil {
			return nil, err
		}
		list = append(list, h)
		if err := r.want(unitHour); err != nil {
			return nil, err
		}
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

// hourClock reads the clock of an hour: "9 am", "midnight", "noon". An hour
// has no minutes.
func (r *reader) hourClock() (int, error) {
	start := r.pos
	c, err := r.clockOf("an hour")
	if err == nil && (c.minute != 0 || c.second != 0) {
		s := r.since(start)
		err = oneError(r.text, s, ErrTimeInvalid, "%q is not an hour", r.at(s))
	}
	return c.hour, err
}

// clockOf reads a clock time with "am" or "pm", "midnight" or "noon". what
// names it in the error for one that is not.
func (r *reader) clockOf(what string) (clock, error) {
	switch {
	case r.take("midnight"):
		return clock{}, nil
	case r.take("noon"):
		return clock{hour: 12}, nil
	}
	m := clockPattern.FindStringSubmatch(r.next(0))
	if m == nil {
		return clock{}, r.unexpected()
	}
	start := r.pos
	r.pos++
	half := r.takeAny("am", "pm")
	c, ok := parseClock(m, half)
	if !ok || half == "" && m[4] == "" {
		s := r.since(start)
		return clock{}, oneError(r.text, s, ErrTimeInvalid, "%q is not %s", r.at(s), what)
	}
	return c, nil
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
	if r.takeAny("thru", "through", "to") != "" {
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
