// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"regexp"
	"slices"
	"strconv"

	cron "github.com/netresearch/go-cron"
)

// months reads the months after "in".
func (r *reader) months() error {
	return r.names(fieldMonth, &r.month, monthNumber)
}

// names reads a list of names and ranges of them into the cron field at to.
func (r *reader) names(field string, to *string, value func(string) (int, bool)) error {
	return r.list(func() (bool, error) {
		start := r.pos
		first, ok := value(r.next(0))
		if !ok {
			return false, nil
		}
		r.pos++
		text := strconv.Itoa(first)
		if r.takeThru() {
			last, ok := value(r.next(0))
			if !ok {
				return false, r.unexpected()
			}
			r.pos++
			text += "-" + strconv.Itoa(last)
		}
		r.addItem(field, to, text, start)
		return true, nil
	})
}

// addItem adds text, which stands for the words from start on, to the cron
// field at to.
func (r *reader) addItem(field string, to *string, text string, start int) {
	r.addTo(to, item{field, text, r.since(start)})
}

// addTo adds it to the cron field at to.
func (r *reader) addTo(to *string, it item) {
	if *to != "" {
		*to += ","
	}
	*to += it.cron
	r.items = append(r.items, it)
}

// days reads a choice of days.
func (r *reader) days() error {
	every := r.take(wordEvery)
	on := !every && r.take("on")
	start := r.pos
	switch {
	case every && r.take("day"), !every && !on && r.take("daily"):
		return nil
	case r.takeAny(wordWeekday, "weekdays") != "":
		r.addItem(fieldDow, &r.dow, "1-5", start)
		return nil
	case r.takeAny("weekend", "weekends") != "":
		r.addItem(fieldDow, &r.dow, "0,6", start)
		return nil
	}
	if _, ok := dayNumber(r.next(0)); ok {
		return r.names(fieldDow, &r.dow, dayNumber)
	}
	return r.monthDays()
}

// monthDays reads days of the month, such as "the 1st and 15th of the month"
// or "the third Friday".
func (r *reader) monthDays() error {
	if !r.nthDay() {
		l := &dayList{r: r}
		if err := l.read(); err != nil {
			return err
		}
	}
	if !r.take("of") {
		return nil
	}
	r.takeAny(wordThe, wordEvery)
	return r.want(unitMonth)
}

// nthDay reads a counted day of the week, such as "the third Friday" or "the
// last Friday", and reports whether one comes next.
func (r *reader) nthDay() bool {
	n := 0
	if r.next(0) == wordThe {
		n = 1
	}
	nth := slices.Index(ordinals, r.next(n)) + 1
	day, ok := dayNumber(r.next(n + 1))
	if !ok || nth == 0 && r.next(n) != wordLast {
		return false
	}
	count := "L"
	if nth > 0 {
		count = strconv.Itoa(nth)
	}
	start := r.pos + n
	r.pos = start + 2
	r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#"+count, start)
	return true
}

// dayList is a list of days of the month. Its items are kept until its end,
// as an ellipsis makes one item of those in front of it.
type dayList struct {
	r     *reader
	start int        // the place of the first day, behind "the"
	items []item     // the parts of the cron field
	runs  []valueRun // the items that are days by number, "1st" or "1st thru 7th"
}

// read reads the list, and adds it to the phrase.
func (l *dayList) read() error {
	r := l.r
	if err := r.list(l.item); err != nil {
		return err
	}
	for _, it := range l.items {
		r.addTo(&r.dom, it)
	}
	for _, run := range l.runs {
		r.phrase.days = append(r.phrase.days, run.values(1, lastDay)...)
	}
	r.phrase.days = unique(r.phrase.days)
	return nil
}

// item reads an item of the list. A number of days has no "the" in front:
// "the 3 days before the last day" could be each of the 3.
func (l *dayList) item() (bool, error) {
	r := l.r
	the := r.take(wordThe)
	if len(l.items) == 0 && r.next(1) != wordWeekday {
		r.take(wordThe) // "the the last day" is a slip that does no harm
	}
	start := r.pos
	if len(l.items) == 0 {
		l.start = start
	}
	switch {
	case len(l.items) > 0 && isEllipsis(r.next(0)):
		r.pos++
		return true, l.ellipsis()
	case !the && r.isBefore(0):
		return true, l.before(start)
	case the && r.take(wordWeekday, "nearest", wordThe):
		return true, l.nearest(start)
	case r.take("first", unitDay):
		l.addRun(valueRun{1, 1, 1}, start)
	case r.take(wordLast, unitDay):
		l.add("L", start)
	case r.take(wordLast, wordWeekday):
		l.add("LW", start)
	default:
		return l.ordinals(start)
	}
	return true, nil
}

// add adds text, which stands for the words from start on.
func (l *dayList) add(text string, start int) {
	l.items = append(l.items, item{fieldDom, text, l.r.since(start)})
}

// addRun adds days by number, which the words from start on name.
func (l *dayList) addRun(run valueRun, start int) {
	l.runs = append(l.runs, run)
	l.add(run.cron(), start)
}

// ordinals reads a day by number or a range of them: "1st", "1st thru 7th",
// or "25th thru 5th", which wraps.
func (l *dayList) ordinals(start int) (bool, error) {
	r := l.r
	if _, ok := ordinalNumber(r.next(0)); !ok {
		return false, nil
	}
	lo, err := r.ordinal()
	if err != nil {
		return false, err
	}
	hi := lo
	if r.takeThru() {
		if hi, err = r.ordinal(); err != nil {
			return false, err
		}
	}
	l.addRun(valueRun{lo, hi, 1}, start)
	return true, nil
}

// ellipsis reads the last day after an ellipsis, and puts one item in place of
// the days in front of it: "1-31/2" for "1st, 3rd, 5th, … 31st".
func (l *dayList) ellipsis() error {
	last, err := l.r.ordinal()
	if err != nil {
		return err
	}
	runs, ok := carryOn(l.runs, last)
	if !ok || len(l.items) != len(l.runs) {
		return l.r.stepError(l.start)
	}
	l.items, l.runs = nil, nil
	l.addRun(runs[0], l.start)
	return nil
}

// nearest reads the day after "the weekday nearest the".
func (l *dayList) nearest(start int) error {
	day, err := l.r.ordinal()
	if err != nil {
		return err
	}
	l.add(strconv.Itoa(day)+"W", start)
	return nil
}

// before reads "3 days before the last day", which isBefore found.
func (l *dayList) before(start int) error {
	r := l.r
	n := number(r.next(0))
	if n < 1 || n > lastDay-1 {
		return &cron.ParseErrors{limitError(r.text, r.words[r.pos].at, fieldDom, 1, lastDay-1)}
	}
	r.pos += 3
	for _, w := range []string{wordThe, wordLast, unitDay} {
		if err := r.want(w); err != nil {
			return err
		}
	}
	l.add("L-"+strconv.Itoa(n), start)
	return nil
}

// isBefore reports whether the words n on are a number of days before another
// day, "3 days before", so that the number is not a time or another value.
func (r *reader) isBefore(n int) bool {
	unit, _ := unitName(r.next(n + 1))
	return isNumber(r.next(n)) && unit == unitDay && r.next(n+2) == wordBefore
}

// lastDay is the last day of the longest months.
const lastDay = 31

var ordinalPattern = regexp.MustCompile(`^(\d+)(st|nd|rd|th)$`)

// ordinalNumber returns the number of an ordinal such as "15th".
func ordinalNumber(low string) (int, bool) {
	m := ordinalPattern.FindStringSubmatch(low)
	if len(m) == 0 || m[1] != "0" && m[1][0] == '0' {
		return 0, false
	}
	n := number(m[1])
	suffix := "th"
	if tens := n / 10 % 10; tens != 1 && n%10 >= 1 && n%10 <= 3 {
		suffix = []string{"st", "nd", "rd"}[n%10-1]
	}
	return n, m[2] == suffix
}

// ordinal reads a day of the month such as "15th".
func (r *reader) ordinal() (int, error) {
	day, ok := ordinalNumber(r.next(0))
	if !ok {
		return 0, r.unexpected()
	}
	r.pos++
	if day < 1 || day > lastDay {
		return 0, &cron.ParseErrors{limitError(r.text, r.words[r.pos-1].at, fieldDom, 1, lastDay)}
	}
	return day, nil
}
