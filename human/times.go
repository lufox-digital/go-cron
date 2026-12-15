// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strconv"
	"strings"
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
	case wordFor, wordWithin, wordDuring:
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
	case r.take(wordDuring):
		return r.namedHours(ts, "in")
	case r.take("in", wordEvery, unitHour):
		return r.everyHourFrom(ts, wordDuring)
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

// want moves past words, or returns the error for what comes instead of one.
func (r *reader) want(words ...string) error {
	for _, w := range words {
		if !r.take(w) {
			return r.unexpected()
		}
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
