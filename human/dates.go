// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// months reads the months after "in".
func (r *reader) months() error {
	return r.list(func() (bool, error) {
		_, ok, err := r.name(fieldMonth, &r.month, monthNumber)
		return ok, err
	})
}

// name reads a name or a range of them into the cron field at to, and returns
// the numbers they stand for. It reports false if no name comes next.
func (r *reader) name(field string, to *string, value func(string) (int, bool)) (valueRun, bool, error) {
	start := r.pos
	first, ok := value(r.next(0))
	if !ok {
		return valueRun{}, false, nil
	}
	r.pos++
	last, text := first, strconv.Itoa(first)
	if r.takeThru() {
		if last, ok = value(r.next(0)); !ok {
			return valueRun{}, false, r.unexpected()
		}
		r.pos++
		text += "-" + strconv.Itoa(last)
	}
	r.addItem(field, to, text, start)
	return valueRun{first, last, 1}, true, nil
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
		r.weekdays = numbers(1, 5)
		r.addItem(fieldDow, &r.dow, "1-5", start)
		return nil
	case r.takeAny("weekend", "weekends") != "":
		r.weekdays = []int{0, lastWeekday}
		r.addItem(fieldDow, &r.dow, "0,6", start)
		return nil
	}
	if _, ok := dayNumber(r.next(0)); ok || r.isNthDay() {
		return r.weekDays(false)
	}
	return r.monthDays()
}

// monthDays reads days of the month, such as "the 1st and 15th of the month",
// and days of the week that are joined with them.
func (r *reader) monthDays() error {
	l := &dayList{r: r}
	if err := l.read(); err != nil {
		return err
	}
	if err := r.ofMonth(); err != nil {
		return err
	}
	return r.joinedDays()
}

// ofMonth reads "of the month", if it comes next.
func (r *reader) ofMonth() error {
	if !r.take("of") {
		return nil
	}
	r.takeAny(wordThe, wordEvery)
	return r.want(unitMonth)
}

// dayJoin is how a text joins days of the week with days of the month.
type dayJoin int

const (
	joinNone   dayJoin = iota
	joinBoth           // "when it falls on": the days that are in both
	joinEither         // "or on any": the days that are in one or in both
)

// joinedDays reads the days of the week behind days of the month, if there
// are any: "when it falls on Friday" or "or on any Monday".
func (r *reader) joinedDays() error {
	start := r.pos
	switch {
	case r.take("or", "on"):
		r.join = joinEither
	case r.take("when"):
		for _, w := range []string{"it", "falls", "on"} {
			if err := r.want(w); err != nil {
				return err
			}
		}
		r.join = joinBoth
	default:
		return nil
	}
	if err := r.weekDays(r.join == joinEither); err != nil {
		return err
	}
	r.joinWords = r.since(start)
	return nil
}

// weekDays reads a list of days of the week, such as "Monday thru Friday" or
// "Monday and the third Friday of the month". Behind "or on", each can have
// "any" in front.
func (r *reader) weekDays(either bool) error {
	if err := r.list(func() (bool, error) { return r.weekDay(either) }); err != nil {
		return err
	}
	r.weekdays = unique(r.weekdays)
	if last := r.items[len(r.items)-1]; !isCounted(last.cron) {
		return nil
	}
	return r.ofMonth()
}

// weekDay reads an item of a list of days of the week. A plain day behind a
// counted one needs "any": in "the first Monday and Friday", Friday could be
// the first one or each.
func (r *reader) weekDay(either bool) (bool, error) {
	some := either && r.take("any")
	switch {
	case some && r.next(0) == wordThe:
		return false, r.unexpected()
	case r.isNthDay():
		r.nthDay()
		return true, nil
	case !some && isCounted(r.dow):
		return false, nil
	}
	run, ok, err := r.name(fieldDow, &r.dow, dayNumber)
	if ok {
		r.weekdays = append(r.weekdays, run.values(0, lastWeekday)...)
	}
	if some && !ok && err == nil {
		err = r.unexpected()
	}
	return ok, err
}

// isCounted reports whether a day of week field has a counted day, such as
// the third Friday, "5#3".
func isCounted(dow string) bool { return strings.Contains(dow, "#") }

// isNthDay reports whether a counted day of the week comes next, such as "the
// third Friday" or "the last Friday".
func (r *reader) isNthDay() bool {
	n := 0
	if r.next(0) == wordThe {
		n = 1
	}
	_, ok := dayNumber(r.next(n + 1))
	return ok && (r.next(n) == wordLast || slices.Contains(ordinals, r.next(n)))
}

// nthDay reads a counted day of the week, which isNthDay found.
func (r *reader) nthDay() {
	r.take(wordThe)
	start := r.pos
	count := "L"
	if nth := slices.Index(ordinals, r.next(0)) + 1; nth > 0 {
		count = strconv.Itoa(nth)
	}
	day, _ := dayNumber(r.next(1))
	r.pos += 2
	r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#"+count, start)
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

// lastDay is the last day of the longest months, and lastWeekday the number of
// Saturday.
const (
	lastDay     = 31
	lastWeekday = 6
)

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

// dayLogic says how a parser joins the two day fields when both name days. It
// runs on the days that are in both, or in either.
type dayLogic struct {
	either   bool
	starStep bool // with either: in both if a field starts with a star, as in "*/2"
}

// findDayLogic returns how p joins the day fields of a spec in layout l.
func findDayLogic(p cron.Parser, l layout) dayLogic {
	const starBit = 1 << 63 // marks a field with a star
	sched, err := p.Parse(l.spec("0", "0 0 */2 * 1"))
	if err != nil {
		return dayLogic{}
	}
	s, ok := sched.(*cron.SpecSchedule)
	if !ok {
		return dayLogic{}
	}
	return dayLogic{either: s.DowOrDom, starStep: s.Dom&starBit != 0}
}

// joinDays returns f with the day fields written so that the parser joins them
// as ph does.
func (p Parser) joinDays(ph *phrase, f fields) (fields, error) {
	if ph.join == joinEither && !p.logic.either {
		e := newError(ph.text, ph.joinWords, cron.ErrOptionRequired, "days that match either choice need a parser with the option")
		e.Options = []string{"DowOrDom"}
		return f, &cron.ParseErrors{e}
	}
	if ph.join == joinEither || !p.logic.either {
		return f, nil
	}
	if p.logic.starStep {
		if step, ok := starStep(ph.days, 1, lastDay); ok {
			f.dom = ph.withStep(fieldDom, step)
			return f, nil
		}
		if step, ok := starStep(ph.weekdays, 0, lastWeekday); ok {
			f.dow = ph.withStep(fieldDow, step)
			return f, nil
		}
	}
	return f, oneError(ph.text, ph.joinWords, ErrNoCronForm,
		"%q has no cron spec for this parser: with DowOrDom, it runs on the days that match either choice", ph.at(ph.joinWords))
}

// starStep returns list as a cron field from lo to hi that starts with a star:
// the shortest step "*/n" that has only values of list, and the other values
// behind it. It reports false if there is no such step.
func starStep(list []int, lo, hi int) (string, bool) {
	for n := 1; n <= min(hi-lo+1, 30); n++ { // a parser takes a step of at most 30 days
		others, steps := slices.Clone(list), valueRun{lo, hi, n}.values(lo, hi)
		others = slices.DeleteFunc(others, func(v int) bool { return (v-lo)%n == 0 })
		if len(others)+len(steps) != len(list) {
			continue
		}
		text := "*/" + strconv.Itoa(n)
		if len(others) > 0 {
			text += "," + joinNumbers(others)
		}
		return text, true
	}
	return "", false
}

// withStep returns the cron field with step in place of its days by number or
// name, in front of the other items, such as "L" or "5#3".
func (ph *phrase) withStep(field, step string) string {
	items := []string{step}
	for _, it := range ph.items {
		if it.field == field && strings.ContainsAny(it.cron, "LW#") {
			items = append(items, it.cron)
		}
	}
	return strings.Join(items, ",")
}
