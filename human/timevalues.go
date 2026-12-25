// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strconv"

	cron "github.com/netresearch/go-cron"
)

// value reads a number from 0 to most, a value of unit. after is the place of
// the word before it, which an error for a missing number points at.
func (r *reader) value(unit string, most, after int) (int, error) {
	return r.bounded(unit, 0, most, after)
}

// bounded reads a number from least to most, a value of unit, as value does.
func (r *reader) bounded(unit string, least, most, after int) (int, error) {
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
	if n < least || n > most {
		return 0, &cron.ParseErrors{limitError(r.text, r.words[r.pos-1].at, unit, least, most)}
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
		list = append(list, run.values(0, most)...)
	}
	return unique(list), nil
}

// valueRun is the values from lo to hi, step apart. One whose hi is less than
// its lo wraps, and has the step 1.
type valueRun struct{ lo, hi, step int }

// cron returns v as an item of a cron field: "1", "1-7" or "1-31/2".
func (v valueRun) cron() string {
	text := strconv.Itoa(v.lo)
	if v.hi != v.lo {
		text += "-" + strconv.Itoa(v.hi)
	}
	if v.step > 1 {
		text += "/" + strconv.Itoa(v.step)
	}
	return text
}

// values returns the values of v in a field from least to most.
func (v valueRun) values(least, most int) []int {
	if v.lo > v.hi {
		return append(numbers(least, v.hi), numbers(v.lo, most)...)
	}
	var list []int
	for n := v.lo; n <= v.hi; n += v.step {
		list = append(list, n)
	}
	return list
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
	least int // 0 but for years
	most  int
	start int // the place of the first word
	runs  []valueRun
	spans []span // the words of each run
	ended bool   // by an ellipsis, which is the last item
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
	case len(l.runs) > 0 && (!isNumber(r.next(0)) || r.isBefore(0) || r.isPlainTime(0)):
		return false, nil // the list ends
	}
	start := r.pos
	lo, err := r.bounded(l.unit, l.least, l.most, r.pos-1)
	if err != nil {
		return false, err
	}
	hi := lo
	if r.takeThru() {
		if hi, err = r.bounded(l.unit, l.least, l.most, r.pos-1); err != nil {
			return false, err
		}
	}
	if hi < lo && l.unit == fieldYear { // years don't start over
		e := newError(r.text, r.since(start), cron.ErrReversedRange, "ends before it starts")
		e.Field = fieldYear
		return false, &cron.ParseErrors{e}
	}
	if _, again := r.wraps[l.unit]; hi < lo && !again {
		r.wraps[l.unit] = valueWrap{lo: lo, hi: hi, at: r.since(start)}
	}
	l.runs = append(l.runs, valueRun{lo, hi, 1})
	l.spans = append(l.spans, r.since(start))
	return true, nil
}

// valueWrap is the first range of seconds, minutes or days of the month that
// runs past the end of the minute, the hour or the month, "50 thru 10", and its
// words.
type valueWrap struct {
	lo, hi int
	at     span
}

// checkValueWrap returns an error if ph has a range of minutes past the end of
// the hour and not every hour, or a range of seconds past the end of the minute
// and not every minute. dates is whether ph names days, months or years. A cron
// spec runs both ends of the range in the hours it names, so "at minutes 50
// thru 10 during the 9 am hour" could mean 9:50 thru 10:10 or the two ends of
// the hour.
func (ph *phrase) checkValueWrap(dates bool) error {
	if ph.times == nil {
		return nil
	}
	hours := dates || isPart(ph.times.hours, lastHour)
	if w, ok := ph.wraps[unitMinute]; ok && hours {
		return ph.wrapError(w, unitHour, "hours, days, months or years")
	}
	if w, ok := ph.wraps[unitSecond]; ok && (hours || isPart(ph.times.minutes, mostValue)) {
		return ph.wrapError(w, unitMinute, "minutes, hours, days, months or years")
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

// ellipsis reads the last value after an ellipsis, and carries the values in
// front of it on to that.
func (l *valueList) ellipsis() error {
	r := l.r
	last, err := r.bounded(l.unit, l.least, l.most, r.pos-1)
	if err != nil {
		return err
	}
	l.ended = true
	runs, ok := carryOn(l.runs, last)
	if !ok {
		return r.stepError(l.start)
	}
	l.runs, l.spans = runs, []span{r.since(l.start)}
	return nil
}

// stepError returns the error for values, the words from start on, whose
// ellipsis doesn't carry on a step.
func (r *reader) stepError(start int) error {
	s := r.since(start)
	return oneError(r.text, s, ErrMisplacedWord,
		"%q is not a step: the values before the ellipsis have to be evenly apart, rising to the last", r.at(s))
}

// carryOn returns runs, the single values in front of an ellipsis, as one run
// that goes on with their step up to last. It reports false if they are fewer
// than two or don't rise evenly to it.
func carryOn(runs []valueRun, last int) ([]valueRun, bool) {
	step, ok := runStep(runs)
	if !ok {
		return nil, false
	}
	from := runs[len(runs)-1].lo
	if last <= from || (last-from)%step != 0 {
		return nil, false
	}
	return []valueRun{{runs[0].lo, last, step}}, true
}

// runStep returns the step between runs that are single values, at least two,
// rising evenly. It reports false if they are not.
func runStep(runs []valueRun) (int, bool) {
	if len(runs) < 2 {
		return 0, false
	}
	step := runs[1].lo - runs[0].lo
	for i, run := range runs {
		if run.lo != run.hi || i > 0 && run.lo-runs[i-1].lo != step {
			return 0, false
		}
	}
	return step, step > 0
}

// note reads the note after a time in parts or a choice of days or years, if
// there is one and the text has had none: "(every 7 minutes, starting over each
// hour)". Each interval in it has to be the step of the list of its unit.
func (r *reader) note() error {
	if r.noted || !r.take("(") {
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
	follows, listed := r.followsStep(unit, step)
	if !listed {
		return r.unexpected()
	}
	r.pos++
	if r.take(",", wordStarting, "over", "each") {
		if whole, ok := unitName(r.next(0)); !ok || whole != wholes[unit].unit {
			return r.unexpected()
		}
		r.pos++
	}
	if !follows {
		s := r.since(start)
		return oneError(r.text, s, ErrNoteMismatch, "%q does not match the %ss of the schedule", r.at(s), unit)
	}
	return nil
}

// followsStep reports whether the values that the text lists for unit are step
// apart, and whether it lists any. The days are those given by number.
func (ph *phrase) followsStep(unit string, step int) (ok, has bool) {
	switch {
	case unit == unitDay && len(ph.days) > 0:
		return isStep(ph.days, step), true
	case unit == unitYear && len(ph.years) > 0:
		return isRunStep(ph.years, step), true
	case ph.times == nil:
		return false, false
	case unit == unitSecond:
		return isStep(ph.times.seconds, step), true
	case unit == unitMinute:
		return isStep(ph.times.minutes, step), true
	case unit == unitHour:
		return isStep(ph.times.hours, step), true
	}
	return false, false
}

// isRunStep is isStep for runs, in any order: one run with the step, or single
// values that far apart.
func isRunStep(runs []valueRun, step int) bool {
	runs = joinRuns(slices.SortedFunc(slices.Values(runs), func(a, b valueRun) int { return a.lo - b.lo }))
	if len(runs) == 1 {
		return runs[0].lo != runs[0].hi && runs[0].step == step
	}
	apart, ok := runStep(runs)
	return ok && apart == step
}

// joinRuns returns runs, which are sorted by their starts, with those that
// overlap or follow each other joined into one: "2026 thru 2028 and 2029 thru
// 2030" is 2026 thru 2030. A run with a step, "2026, 2028, … 2098", stays.
func joinRuns(runs []valueRun) []valueRun {
	var joined []valueRun
	for _, run := range runs {
		last := len(joined) - 1
		if last >= 0 && run.step == 1 && joined[last].step == 1 && run.lo-1 <= joined[last].hi {
			joined[last].hi = max(joined[last].hi, run.hi)
			continue
		}
		joined = append(joined, run)
	}
	return joined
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
