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

// mostValue is the most a second or a minute can be.
const mostValue = 59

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

// topHours reads the hours after "the top of" or "minutes past": "the hour",
// "every hour", "the 9 am hour", "the hours of midnight, 6 am, noon, and 6 pm
// in every day".
func (r *reader) topHours(ts *timeSet) error {
	switch {
	case r.take(wordEvery, unitHour), r.take(wordThe, unitHour):
		return nil
	case r.next(0) == wordThe:
		return r.namedHours(ts)
	}
	return r.unexpected()
}

// hourJoin reads the hours after minutes or seconds, if there are any: "past
// the hour", "in every hour", "during the 9 am hour".
func (r *reader) hourJoin(ts *timeSet) error {
	switch {
	case r.take("past", wordThe, unitHour):
	case r.take("during"):
		return r.namedHours(ts)
	default:
		r.take("in", wordEvery, unitHour)
	}
	return nil
}

// namedHours reads hours by name and the "in every day" that may follow them.
func (r *reader) namedHours(ts *timeSet) error {
	var err error
	if ts.hours, err = r.hourNames(); err != nil {
		return err
	}
	r.take("in", wordEvery, unitDay)
	return nil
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
	switch {
	case r.take("midnight"):
		return 0, nil
	case r.take("noon"):
		return 12, nil
	}
	m := clockPattern.FindStringSubmatch(r.next(0))
	if m == nil {
		return 0, r.unexpected()
	}
	start := r.pos
	r.pos++
	half := r.takeAny("am", "pm")
	c, ok := parseClock(m, half)
	if !ok || half == "" && m[4] == "" || c.minute != 0 || c.second != 0 {
		s := r.since(start)
		return 0, oneError(r.text, s, ErrTimeInvalid, "%q is not an hour", r.at(s))
	}
	return c.hour, nil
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
	return fieldOf(ts.seconds, mostValue), fieldOf(ts.minutes, mostValue), fieldOf(ts.hours, 23) // 23 is the last hour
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
