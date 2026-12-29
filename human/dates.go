// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"math"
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

// leastYear is the least number that a parser with an optional year field takes
// for a year; a smaller one could be another field.
const leastYear = 100

// yearsClause reads the years after "in": "year 2027", or "years" and a list
// that can hold runs and an ellipsis. A run stays a run, however many years it
// has.
func (r *reader) yearsClause() error {
	if r.take(unitYear) {
		start := r.pos
		n, err := r.bounded(fieldYear, leastYear, cron.YearMax, start-1)
		if err == nil {
			r.addYear(valueRun{n, n, 1}, r.since(start))
		}
		return err
	}
	r.pos++ // "years"
	l := &valueList{r: r, unit: fieldYear, least: leastYear, most: cron.YearMax, start: r.pos}
	if err := r.list(l.item); err != nil {
		return err
	}
	for i, run := range l.runs {
		r.addYear(run, l.spans[i])
	}
	return nil
}

// yearWords returns the next word, a number after "in", as a year: "year 2027",
// or "years 2027" in front of more of them, "2027 and 2029" or "2027 thru 2029".
func (r *reader) yearWords() string {
	start := r.pos
	l := &valueList{r: r, unit: fieldYear, least: leastYear, most: cron.YearMax, start: start}
	_ = r.list(l.item) // only how far it reads matters here
	end := r.pos
	r.pos = start
	if end > start+1 {
		return unitYear + "s " + r.next(0)
	}
	return unitYear + " " + r.next(0)
}

// addYear adds a run of years, which the words at s stand for.
func (r *reader) addYear(run valueRun, s span) {
	r.years = append(r.years, run)
	r.addTo(&r.year, item{fieldYear, run.cron(), s})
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
	lead := r.takeAny(wordEvery, "on")
	start := r.pos
	switch {
	case lead == wordEvery && r.take("day"), lead == "" && r.take("daily"):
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
		return r.weekDays(lead)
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
	start, lead := r.pos, r.next(0)
	switch {
	case r.take(wordOr, "on"):
		r.join = joinEither
	case r.take("when"):
		if err := r.want(wordIt, "falls", "on"); err != nil {
			return err
		}
		r.join = joinBoth
	default:
		return nil
	}
	if err := r.weekDays(lead); err != nil {
		return err
	}
	r.joinWords = r.since(start)
	return nil
}

// weekDays reads a list of days of the week, such as "Monday thru Friday" or
// "Monday and the third Friday of the month". lead is the word in front of the
// list, such as "every", or "".
func (r *reader) weekDays(lead string) error {
	from := len(r.dow) // what the list adds to the field starts here
	if err := r.list(func() (bool, error) { return r.weekDay(lead, from) }); err != nil {
		return err
	}
	r.weekdays = unique(r.weekdays)
	if last := r.items[len(r.items)-1]; !isCounted(last.cron) {
		return nil
	}
	return r.ofMonth()
}

// weekDay reads an item of a list of days of the week. Behind "or on", it can
// have "any" in front. Two items are read only with a word that makes them
// clear. A counted day behind "every" needs "the": "every Monday and second
// Friday" could mean a Friday every other week. A plain day behind a counted
// one needs "any": in "the first Monday and Friday", Friday could be the first
// one or each. from is where the list begins in the day of the week field.
func (r *reader) weekDay(lead string, from int) (bool, error) {
	some := lead == wordOr && r.take("any")
	switch {
	case some && r.next(0) == wordThe:
		return false, r.unexpected()
	case r.isNthDay() && (lead != wordEvery || r.next(0) == wordThe):
		r.nthDay()
		return true, nil
	case !some && isCounted(r.dow[from:]):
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
	counts, _ := r.nthCounts()
	return counts != nil
}

// nthDay reads a day of the week with its counts, which isNthDay found.
func (r *reader) nthDay() {
	counts, n := r.nthCounts()
	end := r.pos + n + 1
	r.take(wordThe)
	start := r.pos
	day, _ := dayNumber(r.words[end-1].low)
	r.pos = end
	for _, count := range counts {
		r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#"+count, start)
	}
}

// nthCounts returns the counts in front of a day of the week, as a cron spec has
// them, and how many words on the day is: 1 and 3 for "the first and third
// Friday". It returns nil if something else comes next. "the 1st and the 3rd
// Friday" is something else, and so is a count twice, as in "the 1st and first
// Friday": the 1st could be the day of the month.
func (r *reader) nthCounts() (counts []string, n int) {
	digits := false // a count is a number, "1st"
	for {
		if r.next(n) == wordThe {
			if digits {
				return nil, 0
			}
			n++
		}
		count, isDigit := nthCount(r.next(n))
		if count == "" || slices.Contains(counts, count) {
			return nil, 0
		}
		counts, digits = append(counts, count), digits || isDigit
		n++
		if _, ok := dayNumber(r.next(n)); ok {
			return counts, n
		}
		end := n
		if n = r.afterComma(n); n == end {
			return nil, 0
		}
	}
}

// afterComma returns how many words on the next item of a list is, behind a
// comma, "and" or both at n. It returns n if there are none.
func (r *reader) afterComma(n int) int {
	if r.next(n) == "," {
		n++
	}
	if r.next(n) == wordAnd {
		n++
	}
	return n
}

// nthCount returns the count that a word stands for in a cron spec: "3" for
// "third" and "3rd", "L" for "last", and "" for any other word. isDigit is
// whether the word is a number.
func nthCount(low string) (count string, isDigit bool) {
	if low == wordLast {
		return "L", false
	}
	if i := slices.Index(ordinals, low); i >= 0 {
		return strconv.Itoa(i + 1), false
	}
	if n, ok := ordinalNumber(low); ok && n >= 1 && n <= len(ordinals) {
		return strconv.Itoa(n), true
	}
	return "", false
}

// dayList is a list of days of the month. Its items are kept until its end,
// as an ellipsis makes one item of those in front of it.
type dayList struct {
	r      *reader
	items  []item     // the parts of the cron field
	runs   []valueRun // the items that are days by number, "1st" or "1st thru 7th"
	number bool       // the last item is in runs

	// where the days that an ellipsis carries on begin
	start               int // the place of the first one, behind "the"
	firstItem, firstRun int // its index in items and in runs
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
	again := r.pos // the place of a second "the"
	if len(l.items) == 0 && r.next(1) != wordWeekday {
		r.take(wordThe) // "the the last day" is a slip that does no harm
	}
	start := r.pos
	l.begin(the, start)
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
		ok, err := l.ordinals(start)
		if !ok {
			r.pos = again
		}
		return ok, err
	}
	return true, nil
}

// begin notes the item at start as the first of those that an ellipsis carries
// on, if it is the first of the list, or has "the" in front and follows one that
// is not a day by number: "the weekday nearest the 3rd, the 4th, 6th, 8th, …
// 30th".
func (l *dayList) begin(the bool, start int) {
	if len(l.items) == 0 || the && !l.number {
		l.start, l.firstItem, l.firstRun = start, len(l.items), len(l.runs)
	}
}

// add adds text, which stands for the words from start on.
func (l *dayList) add(text string, start int) {
	l.number = false
	l.items = append(l.items, item{fieldDom, text, l.r.since(start)})
}

// addRun adds days by number, which the words from start on name.
func (l *dayList) addRun(run valueRun, start int) {
	l.runs = append(l.runs, run)
	l.add(run.cron(), start)
	l.number = true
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
	if _, again := r.wraps[unitDay]; hi < lo && !again {
		r.wraps[unitDay] = valueWrap{lo: lo, hi: hi, at: r.since(start)}
	}
	l.addRun(valueRun{lo, hi, 1}, start)
	return true, nil
}

// checkDayWrap returns an error if ph has a range of days past the end of the
// month and doesn't run in every month. A cron spec runs both ends of the range
// in the months it names, so "on the 25th thru 5th in January" could mean
// January 25 thru February 5 or the two ends of January.
func (ph *phrase) checkDayWrap() error {
	w, ok := ph.wraps[unitDay]
	stepped := ph.repeat != nil && ph.repeat.unit == unitMonth && ph.repeat.n > 1
	if !ok || ph.month == "" && ph.year == "" && !stepped {
		return nil
	}
	return oneError(ph.text, w.at, ErrNoCronForm,
		"%q runs past the end of the month, which a cron spec can't carry into the next month when months or years are named; "+
			"write two ranges, \"1st thru %s and %s thru 31st\"", ph.at(w.at), ordinalOf(w.hi), ordinalOf(w.lo))
}

// ellipsis reads the last day after an ellipsis, and puts one item in place of
// the days in front of it: "1-31/2" for "1st, 3rd, 5th, … 31st".
func (l *dayList) ellipsis() error {
	last, err := l.r.ordinal()
	if err != nil {
		return err
	}
	runs, ok := carryOn(l.runs[l.firstRun:], last)
	if !ok || len(l.items)-l.firstItem != len(l.runs)-l.firstRun {
		return l.r.stepError(l.start)
	}
	l.items, l.runs = l.items[:l.firstItem], l.runs[:l.firstRun]
	l.addRun(runs[0], l.start)
	return nil
}

// nearest reads the day after "the weekday nearest the".
func (l *dayList) nearest(start int) error {
	day, err := l.r.ordinal()
	if err != nil {
		return err
	}
	l.r.nearest = append(l.r.nearest, day)
	l.add(strconv.Itoa(day)+"W", start)
	return nil
}

// before reads "3 days before the last day", which isBefore found.
func (l *dayList) before(start int) error {
	n, err := l.r.beforeLast()
	if err != nil {
		return err
	}
	l.r.before = append(l.r.before, n)
	l.add("L-"+strconv.Itoa(n), start)
	return nil
}

// beforeLast reads "3 days before the last day", which isBefore found, and
// returns the 3.
func (r *reader) beforeLast() (int, error) {
	n := number(r.next(0))
	if n < 1 || n > lastDay-1 {
		return 0, &cron.ParseErrors{limitError(r.text, r.words[r.pos].at, fieldDom, 1, lastDay-1)}
	}
	r.pos += 3
	return n, r.want(wordThe, wordLast, unitDay)
}

// isBefore reports whether the words n on are a number of days before another
// day, "3 days before", so that the number is not a time or another value.
func (r *reader) isBefore(n int) bool {
	unit, _ := unitName(r.next(n + 1))
	return isNumber(r.next(n)) && unit == unitDay && r.next(n+2) == wordBefore
}

// lastDay is the last day of the longest months, safeDay the last one that
// every month has, and lastWeekday the number of Saturday.
const (
	lastDay     = 31
	safeDay     = 28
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
	return n, m[2] == ordinalSuffix(n)
}

// ordinalOf returns n as an ordinal, "15th".
func ordinalOf(n int) string { return strconv.Itoa(n) + ordinalSuffix(n) }

// ordinalSuffix returns the letters behind n in an ordinal: "st" for 21.
func ordinalSuffix(n int) string {
	if tens := n / 10 % 10; tens != 1 && n%10 >= 1 && n%10 <= 3 {
		return []string{"st", "nd", "rd"}[n%10-1]
	}
	return "th"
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

// isShortMonths reports whether a clause about days that some months lack comes
// next, behind the choice of days: "; the 31st runs only in months that have
// one".
func (r *reader) isShortMonths() bool {
	_, ok := r.clauses[clauseDays]
	return ok && r.next(0) == ";" && (r.next(1) == wordThe || r.next(1) == wordIt || r.isBefore(1))
}

// shortMonths reads the clauses that isShortMonths finds. Like a note, each has
// to be true for the days of the text, and changes nothing.
func (r *reader) shortMonths() error {
	for r.isShortMonths() {
		r.pos++ // ";"
		read := r.shortBefore
		if r.next(0) == wordThe {
			read = r.shortDays
		}
		if err := read(); err != nil {
			return err
		}
	}
	return nil
}

// shortDays reads a clause about days by number: "the 31st runs only in months
// that have one", "the 30th and 31st run only in months that have them".
func (r *reader) shortDays() error {
	start, count := r.pos, 0
	r.pos++ // "the"
	err := r.list(func() (bool, error) {
		if count > 0 {
			start = r.pos
		}
		if _, ok := ordinalNumber(r.next(0)); !ok {
			return false, nil
		}
		day, err := r.ordinal()
		if err != nil {
			return false, err
		}
		count++
		return true, r.checkShort(day > safeDay, r.hasDay(day), start)
	})
	if err != nil {
		return err
	}
	runs, one := "runs", "one"
	if count > 1 {
		runs, one = "run", "them"
	}
	return r.want(runs, "only", "in", unitMonth+"s", "that", "have", one)
}

// hasDay reports whether the text has a day of the month by number, or the
// weekday nearest it.
func (ph *phrase) hasDay(day int) bool {
	return slices.Contains(ph.days, day) || slices.Contains(ph.nearest, day)
}

// checkShort returns the error for a day that a clause is about, the words from
// start on, if it is not short, so that every month has it, or the text
// doesn't have it.
func (r *reader) checkShort(short, has bool, start int) error {
	s := r.since(start)
	switch {
	case !has:
		return oneError(r.text, s, ErrNoteMismatch, "%q is not a day that the schedule names", r.at(s))
	case !short:
		return oneError(r.text, s, ErrNoteMismatch, "%q is in every month", r.at(s))
	}
	return nil
}

// shortBefore reads a clause about a number of days before the last day: "it
// runs only in months of 31 days", "28 days before the last day runs only in
// months of 29 days or more".
func (r *reader) shortBefore() error {
	start := r.pos
	n, has := r.onlyBefore()
	if !r.take(wordIt) {
		var err error
		if n, err = r.beforeLast(); err != nil {
			return err
		}
		has = slices.Contains(r.before, n)
	}
	if err := r.checkShort(n >= safeDay, has, start); err != nil {
		return err
	}
	if err := r.want("runs", "only", "in"); err != nil {
		return err
	}
	return r.monthsOf(n + 1)
}

// onlyBefore returns the 3 of "3 days before the last day" if that is all the
// text says about days of the month that it runs on, so that "it" stands for
// that day.
func (ph *phrase) onlyBefore() (int, bool) {
	if len(ph.before) != 1 || ph.join == joinEither {
		return 0, false
	}
	n := ph.before[0]
	return n, ph.dom == "L-"+strconv.Itoa(n)
}

// monthsOf reads the months that have a number of days, "months of 29 days or
// more" or "months of 31 days", as no month has more.
func (r *reader) monthsOf(days int) error {
	start := r.pos
	if err := r.want(unitMonth+"s", "of"); err != nil {
		return err
	}
	n, err := r.value(unitDay, math.MaxInt, r.pos-1)
	if err != nil {
		return err
	}
	if err := r.want(unitDay + "s"); err != nil {
		return err
	}
	if more := r.take(wordOr, "more"); n != days || more != (days < lastDay) {
		right := "months of " + strconv.Itoa(days) + " days"
		if days < lastDay {
			right += " or more"
		}
		s := r.since(start)
		return oneError(r.text, s, ErrNoteMismatch, "%q has to be %q", r.at(s), right)
	}
	return nil
}
