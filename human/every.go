// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	cron "github.com/netresearch/go-cron"
)

// repeat is "every N units", in the largest unit that comes out whole: 120
// minutes are 2 hours.
type repeat struct {
	n        int
	unit     string        // empty if not even a second comes out whole
	duration time.Duration // 0 for months
	minute   int           // the minute of the hour, for hours
	origin   string        // the descriptor for an interval, or originRestart
	words    span          // without the origin
}

// originRestart is the origin of a repeat that starts over, as a step in a
// cron spec does.
const originRestart = "starting over"

// The units of a repeat. A year is 12 months.
const (
	unitSecond = "second"
	unitMinute = "minute"
	unitHour   = "hour"
	unitDay    = "day"
	unitWeek   = "week"
	unitMonth  = "month"
	unitYear   = "year"
)

var units = []string{unitSecond, unitMinute, unitHour, unitDay, unitWeek, unitMonth, unitYear}

const (
	day  = 24 * time.Hour
	week = 7 * day
)

// durations has the units of a fixed length, longest first. A week is not
// among them, as only one is a unit of its own: 2 weeks are 14 days.
var durations = []struct {
	unit   string
	length time.Duration
}{
	{unitDay, day}, {unitHour, time.Hour}, {unitMinute, time.Minute}, {unitSecond, time.Second},
}

// wholes has the unit that a unit starts over in, and how many fill it. No
// number of days fills every month.
var wholes = map[string]struct {
	unit string
	size int
}{
	unitSecond: {unitMinute, 60},
	unitMinute: {unitHour, 60},
	unitHour:   {unitDay, 24},
	unitDay:    {unitMonth, 31},
	unitMonth:  {unitYear, 12},
}

// adverbs has the words that stand for a unit.
var adverbs = map[string]string{
	"hourly": unitHour, "weekly": unitWeek, "monthly": unitMonth, "yearly": unitYear,
}

// unitName returns the unit that a word names.
func unitName(low string) (string, bool) {
	low = strings.TrimSuffix(low, "s")
	return low, slices.Contains(units, low)
}

// minutePast reads "at the top of the hour" and "at 15 minutes past the hour",
// and reports false if neither comes next.
func (r *reader) minutePast() (bool, error) {
	start := r.pos
	minute := 0
	if !r.take("at", "the", "top", "of") {
		if !isNumber(r.next(1)) || r.next(2) != unitMinute && r.next(2) != unitMinute+"s" {
			return false, nil
		}
		at := r.words[r.pos+1].at
		minute = number(r.next(1))
		if minute > 59 {
			return false, &cron.ParseErrors{limitError(r.text, at, unitMinute, 0, 59)}
		}
		r.pos += 3
		if !r.take("past") {
			return false, r.unexpected()
		}
	}
	if r.takeAny("the", "every") == "" || !r.take(unitHour) {
		return false, r.unexpected()
	}
	r.repeat = &repeat{n: 1, unit: unitHour, duration: time.Hour, minute: minute, words: r.since(start)}
	return true, nil
}

// isNumber reports whether a word is a number.
func isNumber(low string) bool {
	return low != "" && strings.Trim(low, "0123456789") == ""
}

// every reads "every N units".
func (r *reader) every() error {
	start := r.pos
	rep, err := r.amount()
	if err != nil {
		return err
	}
	rep.words = r.since(start)
	r.repeat = rep
	return nil
}

// amount reads "every N units" or a word that stands for it.
func (r *reader) amount() (*repeat, error) {
	if unit, ok := adverbs[r.next(0)]; ok {
		r.pos++
		return newRepeat(1, unit), nil
	}
	r.take("every")
	start := r.pos
	n, counted := 1, true
	switch w := r.next(0); {
	case r.take("other"):
		n = 2
	case isNumber(w):
		r.pos++
		n = number(w)
	case w != "" && w[0] >= '0' && w[0] <= '9':
		d, err := time.ParseDuration(w)
		if err != nil {
			return nil, r.unexpected()
		}
		r.pos++
		return newDuration(d), r.checkAmount(int(min(d, 1)), r.words[start].at, 1)
	default:
		counted = false
	}
	unit, ok := unitName(r.next(0))
	if !ok {
		return nil, r.unexpected()
	}
	r.pos++
	if !counted && unit == unitSecond {
		// "every second Friday" is not every second.
		_, isUnit := unitName(r.next(0))
		if _, isDay := dayNumber(r.next(0)); isDay || isUnit {
			return nil, r.unexpected()
		}
	}
	if err := r.checkAmount(n, r.words[start].at, int(math.MaxInt64/unitLength(unit))); err != nil {
		return nil, err
	}
	return newRepeat(n, unit), nil
}

// checkAmount returns the error for a number of units, at s, that is not from 1
// to most.
func (r *reader) checkAmount(n int, s span, most int) error {
	if n < 1 {
		e := newError(r.text, s, cron.ErrStepNotPositive, "must be at least 1")
		e.Min = 1
		return &cron.ParseErrors{e}
	}
	if n > most {
		return &cron.ParseErrors{limitError(r.text, s, "", 1, most)}
	}
	return nil
}

// unitLength returns how long a unit is at most.
func unitLength(unit string) time.Duration {
	switch unit {
	case unitWeek:
		return week
	case unitMonth, unitYear:
		return 366 * day
	}
	for _, d := range durations {
		if d.unit == unit {
			return d.length
		}
	}
	return 0
}

// newRepeat returns the repeat for n units.
func newRepeat(n int, unit string) *repeat {
	switch {
	case unit == unitMonth:
		return &repeat{n: n, unit: unitMonth}
	case unit == unitYear:
		return &repeat{n: 12 * n, unit: unitMonth}
	case unit == unitWeek && n == 1:
		return &repeat{n: 1, unit: unitWeek, duration: week}
	default:
		return newDuration(time.Duration(n) * unitLength(unit))
	}
}

// newDuration returns the repeat for a duration.
func newDuration(length time.Duration) *repeat {
	for _, d := range durations {
		if length%d.length == 0 {
			return &repeat{n: int(length / d.length), unit: d.unit, duration: length}
		}
	}
	return &repeat{duration: length}
}

// origin reads from where the repeat counts.
func (r *reader) origin() error {
	start, rep := r.pos, r.repeat
	switch {
	case r.take("starting", "over", "each"):
		if unit, ok := unitName(r.next(0)); !ok || unit != wholes[rep.unit].unit {
			return r.unexpected()
		}
		r.pos++
		rep.origin = originRestart
		return nil
	case r.take("from", "when", "scheduling", "started"):
		rep.origin = "@every_start"
	case r.take("from", "unix", "epoch"):
		rep.origin = "@every_aligned"
	default:
		r.pos++
		return r.unexpected()
	}
	if rep.duration == 0 {
		s := r.since(start)
		return oneError(r.text, s, ErrMisplacedWord, "%q does not go with %q", r.at(s), r.at(rep.words))
	}
	return nil
}

// isInterval reports whether rep is a fixed time from run to run.
func (rep *repeat) isInterval() bool {
	return rep != nil && rep.origin != "" && rep.origin != originRestart
}

// interval returns the descriptor for an interval.
func (rep *repeat) interval() string {
	d := rep.duration
	text := d.String()
	switch {
	case d%time.Hour == 0:
		text = strconv.Itoa(int(d/time.Hour)) + "h"
	case d%time.Minute == 0:
		text = strconv.Itoa(int(d/time.Minute)) + "m"
	}
	return cmp.Or(rep.origin, "@every_start") + " " + text
}

// isEven reports whether a cron spec can say rep.
func (rep *repeat) isEven() bool {
	size := wholes[rep.unit].size
	switch {
	case rep.n == 1:
		return true
	case rep.origin == originRestart:
		return rep.n < size
	case rep.unit == unitDay, rep.unit == "":
		return false
	default:
		return rep.n <= size && size%rep.n == 0
	}
}

// repeatFields returns f with the fields for ph's repeat.
func (ph *phrase) repeatFields(f fields) (fields, error) {
	rep := ph.repeat
	if !rep.isEven() {
		return f, ph.unevenError()
	}
	step := "*"
	if rep.n > 1 {
		step = "*/" + strconv.Itoa(rep.n)
	}
	switch rep.unit {
	case unitSecond:
		f.second, f.minute, f.hour = step, "*", "*"
	case unitMinute:
		f.second, f.minute, f.hour = "0", step, "*"
	case unitHour:
		f.second, f.minute, f.hour = "0", strconv.Itoa(rep.minute), step
	case unitDay:
		f.dom = step
	case unitWeek:
		f.dow = starOr(f.dow, "0")
	case unitMonth:
		if f.dow == "*" {
			f.dom = starOr(f.dom, "1")
		}
		switch {
		case rep.n == wholes[unitMonth].size:
			f.month = starOr(f.month, "1")
		case rep.n > 1:
			f.month = step
		}
	}
	return f, nil
}

// checkRepeat returns an error if a clause of ph doesn't go with its repeat.
func (ph *phrase) checkRepeat() error {
	if ph.repeat == nil {
		return nil
	}
	for _, kind := range []clauseKind{clauseTime, clauseDays, clauseMonth} {
		if s, ok := ph.clauses[kind]; ok && !ph.goesWithRepeat(kind) {
			return oneError(ph.text, s, ErrMisplacedWord, "%q does not go with %q", ph.at(s), ph.at(ph.repeat.words))
		}
	}
	return nil
}

// goesWithRepeat reports whether a clause of ph goes with its repeat.
func (ph *phrase) goesWithRepeat(kind clauseKind) bool {
	rep := ph.repeat
	if rep.isInterval() {
		return false
	}
	counted := strings.Contains(ph.dow, "#") // such as the third Friday
	switch rep.unit {
	case unitDay:
		if rep.isCountedDays() {
			return kind == clauseTime && len(ph.clocks) == 1
		}
		return kind != clauseDays
	case unitWeek:
		return kind != clauseDays || ph.dow != "" && !counted
	case unitMonth:
		switch kind {
		case clauseDays:
			return ph.dom != "" || counted
		case clauseMonth:
			return rep.n == 1 || rep.n == wholes[unitMonth].size
		default:
			return true
		}
	default:
		return kind != clauseTime
	}
}

// unevenError returns the error for a repeat that no cron spec can say.
func (ph *phrase) unevenError() error {
	rep := ph.repeat
	words := ph.at(rep.words)
	if rep.unit == unitMonth && rep.n > wholes[unitMonth].size {
		return oneError(ph.text, rep.words, ErrNoCronForm, "%q can't be a schedule, because it is more than a year", words)
	}
	whole := wholes[rep.unit]
	var offers []string
	if rep.n > 1 && rep.n < whole.size {
		offers = append(offers, ", starting over each "+whole.unit)
	}
	if rep.duration > 0 {
		offers = append(offers, " from Unix epoch", " from when scheduling started")
	}
	for i, offer := range offers {
		offers[i] = strconv.Quote(words + offer)
	}
	last := len(offers) - 1
	text := strings.Join(offers[:last], ", ")
	if last > 0 {
		text += " or "
	}
	return oneError(ph.text, rep.words, ErrUneven, "%q does not come out even in %s, write %s",
		words, article(whole.unit), text+offers[last])
}

// article returns unit with "a" or "an" in front.
func article(unit string) string {
	switch unit {
	case "":
		return "a second"
	case unitHour:
		return "an hour"
	default:
		return "a " + unit
	}
}
