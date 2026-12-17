// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	cron "github.com/netresearch/go-cron"
)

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
	hi, start := lo, r.pos-1
	if r.takeThru() {
		if hi, err = r.value(l.unit, l.most, r.pos-1); err != nil {
			return false, err
		}
	}
	if _, again := r.wraps[l.unit]; hi < lo && !again {
		r.wraps[l.unit] = valueWrap{lo: lo, hi: hi, at: r.since(start)}
	}
	l.runs = append(l.runs, [2]int{lo, hi})
	return true, nil
}

// valueWrap is the first range of minutes or seconds that runs past the end of
// the hour or the minute, "50 thru 10", and its words.
type valueWrap struct {
	lo, hi int
	at     span
}

// checkValueWrap returns an error if ph has a range of minutes past the end of
// the hour and not every hour, or a range of seconds past the end of the minute
// and not every minute. dates is whether ph names days or months. A cron spec
// runs both ends of the range in the hours it names, so "at minutes 50 thru 10
// during the 9 am hour" could mean 9:50 thru 10:10 or the two ends of the hour.
func (ph *phrase) checkValueWrap(dates bool) error {
	if ph.times == nil {
		return nil
	}
	hours := dates || isPart(ph.times.hours, lastHour)
	if w, ok := ph.wraps[unitMinute]; ok && hours {
		return ph.wrapError(w, unitHour, "hours, days or months")
	}
	if w, ok := ph.wraps[unitSecond]; ok && (hours || isPart(ph.times.minutes, mostValue)) {
		return ph.wrapError(w, unitMinute, "minutes, hours, days or months")
	}
	return nil
}

// isPart reports whether list, values from 0 to most, lacks one of them. A nil
// list is every value.
func isPart(list []int, most int) bool { return list != nil && len(list) <= most }

// wrapError returns the error for w, which runs past the end of whole when the
// text names some of named.
func (ph *phrase) wrapError(w valueWrap, whole, named string) error {
	return oneError(ph.text, w.at, ErrNoCronForm,
		"%q runs past the end of the %s, which a cron spec can't carry into the next %[2]s when %s are named; "+
			"write two ranges, \"0 thru %d and %d thru %d\"", ph.at(w.at), whole, named, w.hi, w.lo, mostValue)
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
