// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"errors"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// phrase is what a text in English says. Each clause is empty when the text
// doesn't have it.
type phrase struct {
	text    string
	zone    string // the name of a time zone
	clocks  []clock
	times   *timeSet // a time in parts, in place of clocks
	wrap    span     // the first range of hours in times that runs past midnight
	wraps   map[string]valueWrap
	dom     string // these three as in a cron spec
	month   string
	dow     string
	repeat  *repeat
	clauses map[clauseKind]span
	items   []item
}

// clauseKind is a kind of clause; a text has at most one of each. Its value is
// what an error calls the second one.
type clauseKind string

const (
	clauseTime  clauseKind = "time"
	clauseDays  clauseKind = "choice of days"
	clauseMonth clauseKind = "choice of months"

	clauseNote clauseKind = "note"

	clauseRepeat clauseKind = "interval"
	clauseOrigin clauseKind = "start"
	clauseZone   clauseKind = "time zone"
)

// clock is a time of the day.
type clock struct{ hour, minute, second int }

// isTwelve reports whether a 12-hour clock has the hour of c as well, so that
// without "am" or "pm" it could be one of two.
func (c clock) isTwelve() bool { return c.hour >= 1 && c.hour <= 12 }

// Words that start a clause, or something in one.
const (
	wordEvery    = "every"
	wordFrom     = "from"
	wordStarting = "starting"
	wordDuring   = "during"
	wordWith     = "with"
	wordFor      = "for"
	wordWithin   = "within"
	wordThe      = "the"
	wordAnd      = "and"
	wordUTC      = "utc"
	wordGMT      = "gmt" // UTC+0 all year, unlike EST
)

// item is a part of a cron field, and the words that stand for it.
type item struct {
	field, cron string
	words       span
}

// The keys of the cron fields, as in [cron.ParseError].
const (
	fieldDom   = "day_of_month"
	fieldMonth = "month"
	fieldDow   = "day_of_week"
)

// word is a word of a text, in lower case, or a comma, parenthesis or
// semicolon.
type word struct {
	low string
	at  span
}

// reader reads a text word by word.
type reader struct {
	phrase
	words []word
	pos   int // of the next word

	bare span // a time that could be in the morning or in the evening
	half bool // a time has "am" or "pm"

	early    int  // 1 + the place of an origin before its repeat, or 0
	checking bool // whether this reads a suggestion, which then has none

	lead  *runPart // a part of one run in front of an hour range, until it is added
	noted bool     // a note has been read
}

// read returns what text, which is in English, says.
func read(text string) (*phrase, error) { return readText(text, false) }

// readText is read, for a suggestion if checking.
func readText(text string, checking bool) (*phrase, error) {
	start, err := markStart(text)
	if err != nil {
		return nil, err
	}
	lang := langPrefix.FindString(text[start:])
	zone := zonePrefix.FindString(text[start+len(lang):])
	r := &reader{phrase: phrase{text: text, clauses: map[clauseKind]span{}, wraps: map[string]valueWrap{}}, words: splitWords(text, start+len(lang)+len(zone)), checking: checking}
	if err := r.prefixZone(start+len(lang), zone); err != nil {
		return nil, err
	}
	if len(r.words) == 0 {
		given := strings.TrimRight(text[start:], space)
		return nil, oneError(text, span{start, len(given)}, ErrMissingWord, "something is missing after %q", given)
	}
	for r.isOpen() || r.pos < len(r.words) {
		if r.pos > 0 {
			r.take(",")
			r.secondTime()
		}
		start := r.pos
		kind, err := r.clause()
		if err != nil {
			return nil, err
		}
		if err := r.addClause(kind, r.since(start)); err != nil {
			return nil, err
		}
	}
	if err := r.earlyOrigin(); err != nil {
		return nil, err
	}
	return &r.phrase, nil
}

// secondTime moves past "and" in front of a time when the text has one, so
// that "at 9 am and at 5 pm" reads as a second time, which is an error.
func (r *reader) secondTime() {
	if _, ok := r.clauses[clauseTime]; ok && r.next(1) == "at" {
		r.take("and")
	}
}

// markStart returns where langEnglish is in text, which isEnglish accepts, or an
// error for another mark, or for a time zone in front of the mark. The mark is
// checked first, so that moving the zone behind it doesn't lead to a second
// error.
func markStart(text string) (int, error) {
	start := len(text) - len(strings.TrimLeft(text, space))
	zone := zonePrefix.FindString(text[start:])
	mark := strings.TrimRight(langPrefix.FindString(text[start+len(zone):]), space)
	if mark != langEnglish {
		return 0, &cron.ParseErrors{markError(text, start+len(zone), mark)}
	}
	if zone != "" {
		zone = strings.TrimRight(zone, space)
		return 0, oneError(text, span{start, len(zone)}, ErrMisplacedWord, "%q comes after %q", zone, langEnglish)
	}
	return start, nil
}

// markError returns the error for mark, at start in text, which is not
// langEnglish.
func markError(text string, start int, mark string) *cron.ParseError {
	code := span{start + len(langMark), len(mark) - len(langMark)}
	switch {
	case code.n <= 0: // < 0 only if isEnglish and langPrefix ever disagree
		return newError(text, span{start, len(mark)}, ErrMissingWord, "the language code is missing after %q", langMark)
	case !isLanguageCode(text[code.off : code.off+code.n]):
		return newError(text, code, ErrUnknownWord, "%q is not a language code, which has 2 or 3 letters", text[code.off:code.off+code.n])
	case strings.EqualFold(mark, langEnglish):
		e := newError(text, span{start, len(mark)}, ErrUnknownWord, "%q has to be in lower case", mark)
		e.Suggestion = langEnglish
		return e
	default:
		return newError(text, code, ErrLanguageUnsupported, "language %q is not supported", text[code.off:code.off+code.n])
	}
}

// isLanguageCode reports whether code has the form of an ISO 639 code: 2 or 3
// letters.
func isLanguageCode(code string) bool {
	if len(code) < 2 || len(code) > 3 {
		return false
	}
	for _, c := range []byte(code) {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}

// isOpen reports whether the text says nothing about times or days yet.
func (r *reader) isOpen() bool {
	_, zone := r.clauses[clauseZone]
	return len(r.clauses) == 0 || zone && len(r.clauses) == 1
}

// splitWords returns the words of text from off on.
func splitWords(text string, off int) []word {
	found := wordPattern.FindAllStringIndex(text[off:], -1)
	words := make([]word, 0, len(found))
	for _, m := range found {
		at := span{off + m[0], m[1] - m[0]}
		words = append(words, word{low: strings.ToLower(text[at.off : at.off+at.n]), at: at})
	}
	return words
}

var wordPattern = regexp.MustCompile(`[,();]|[^\s,();]+`)

// langPrefix matches the language mark in front of a text, and zonePrefix a time
// zone behind it.
var (
	langPrefix = regexp.MustCompile(`^(?i:` + langMark + `)\S*\s*`)
	zonePrefix = regexp.MustCompile(`^(?:CRON_)?TZ=\S*\s*`)
)

// addClause notes the clause at s, which must be the first of its kind.
func (r *reader) addClause(kind clauseKind, s span) error {
	if _, ok := r.clauses[kind]; ok {
		return oneError(r.text, s, ErrMisplacedWord, "%q is a second %s", r.at(s), string(kind))
	}
	r.clauses[kind] = s
	return nil
}

// next returns the word that is n words on, or "" past the end.
func (r *reader) next(n int) string {
	if r.pos+n >= len(r.words) {
		return ""
	}
	return r.words[r.pos+n].low
}

// take moves past words, and reports whether they come next.
func (r *reader) take(words ...string) bool {
	for i, w := range words {
		if r.next(i) != w {
			return false
		}
	}
	r.pos += len(words)
	return true
}

// takeAny moves past the next word if it is one of words, and returns it.
func (r *reader) takeAny(words ...string) string {
	w := r.next(0)
	if w == "" || !slices.Contains(words, w) {
		return ""
	}
	r.pos++
	return w
}

// takeThru moves past a word that joins the ends of a range, and reports
// whether one comes next.
func (r *reader) takeThru() bool { return r.takeAny("thru", "through", "to") != "" }

// since returns the place of the words from the one at start to the last one
// that was read.
func (r *reader) since(start int) span {
	off := r.words[start].at.off
	last := r.words[r.pos-1].at
	return span{off, last.off + last.n - off}
}

// at returns the words at s as they are written.
func (ph *phrase) at(s span) string { return ph.text[s.off : s.off+s.n] }

// unexpected returns the error for the next word, or for a missing one.
func (r *reader) unexpected() error {
	if r.pos >= len(r.words) {
		s := r.words[len(r.words)-1].at
		return oneError(r.text, s, ErrMissingWord, "something is missing after %q", r.at(s))
	}
	w := r.words[r.pos]
	if isKnown(w.low) {
		return oneError(r.text, w.at, ErrMisplacedWord, "%q does not fit here", r.at(w.at))
	}
	e := newError(r.text, w.at, ErrUnknownWord, "%q is not a word for a schedule", r.at(w.at))
	if s := suggest(w.low); s != "" && !r.checking && fits(r.text, w.at, s) {
		e.Suggestion = s
	}
	return &cron.ParseErrors{e}
}

// fits reports whether suggestion, in place of the word at s in text, is read
// without an error there, and keeps text within cron.MaxSpecLength. A mistake
// further on doesn't count.
func fits(text string, s span, suggestion string) bool {
	if len(text)-s.n+len(suggestion) > cron.MaxSpecLength {
		return false
	}
	_, err := readText(text[:s.off]+suggestion+text[s.off+s.n:], true)
	var errs *cron.ParseErrors
	if !errors.As(err, &errs) {
		return err == nil
	}
	return (*errs)[0].Offset >= s.off+len(suggestion)
}

// clause reads a clause and returns its kind.
func (r *reader) clause() (clauseKind, error) {
	switch r.next(0) {
	case "at":
		return clauseTime, r.atClause()
	case "in":
		r.pos++
		if _, ok := monthNumber(r.next(0)); ok || r.next(0) == "" {
			return clauseMonth, r.months()
		}
		return clauseZone, r.zoneClause()
	case wordUTC, wordGMT:
		return clauseZone, r.zoneClause()
	case wordStarting, wordFrom:
		return r.fromClause()
	case "(":
		if r.isLateNote() {
			return clauseNote, r.note()
		}
	case wordEvery:
		if kind, read := r.everyClause(); read != nil {
			return kind, read()
		}
	}
	if _, ok := adverbs[r.next(0)]; ok {
		return clauseRepeat, r.every()
	}
	if r.cityWords() > 0 {
		return clauseZone, r.zoneClause()
	}
	return clauseDays, r.days()
}

// everyClause returns the kind of a clause that starts with "every", and what
// reads it: a time in parts, an hour step or a repeat. It returns nil for a
// choice of days, "every day" or "every Monday".
func (r *reader) everyClause() (kind clauseKind, read func() error) {
	_, isDay := dayNumber(r.next(1))
	switch {
	case r.isTimeParts():
		return clauseTime, r.timeParts
	case r.isHourStep():
		return clauseTime, r.stepTime
	case isDay || slices.Contains([]string{unitDay, "weekday", "weekdays", "weekend", "weekends"}, r.next(1)):
		return "", nil
	}
	return clauseRepeat, r.every
}

// atClause reads a clause that starts with "at": a time in parts, or times of
// the day, of which one can be a part of one run in front of a time in parts.
func (r *reader) atClause() error {
	if r.isTimeParts() {
		return r.timeParts()
	}
	start := r.pos
	r.pos++
	if err := r.times(); err != nil {
		return err
	}
	return r.leadParts(start)
}

// fromClause reads a clause that starts with "from" or "starting": the span
// form when a clock time follows "from", and otherwise an origin. A range of
// clock times after a time or a repeat is an error.
func (r *reader) fromClause() (clauseKind, error) {
	if r.next(0) != wordFrom || !r.isClock(1) {
		return clauseOrigin, r.origin()
	}
	for _, kind := range []clauseKind{clauseTime, clauseRepeat} {
		if s, ok := r.clauses[kind]; ok {
			return clauseTime, r.rangeAfter(s)
		}
	}
	return clauseTime, r.span()
}

// rangeAfter returns the error for a range of clock times after the time or
// the repeat at s: one that no range follows, "every 15 minutes from 9 am thru
// 5 pm", or one that its range has to follow directly, "every hour on Monday
// from 9 am thru 5 pm".
func (r *reader) rangeAfter(s span) error {
	start := r.pos
	if _, err := r.clockRanges(); err != nil {
		return err
	}
	words := r.since(start)
	if r.takesRange(s, words) {
		return oneError(r.text, words, ErrMisplacedWord,
			"%q has to come directly after %q, with no comma or other words between them", r.at(words), r.at(s))
	}
	return oneError(r.text, words, ErrMisplacedWord,
		"%q does not go with %q; a range of hours follows \"every minute\", \"every hour\" or \"every N hours\", "+
			"as in \"at minutes 0 and 30 in every hour from 9 am thru 5 pm\"", r.at(words), r.at(s))
}

// takesRange reports whether the range of clock times at words has a place
// directly after the time or the repeat at s. Whether its ends are right
// doesn't matter. It reports false when checking, which ends the recursion.
func (r *reader) takesRange(s, words span) bool {
	if r.checking {
		return false
	}
	_, err := readText(langEnglish+" "+r.at(s)+" "+r.at(words), true)
	return !errors.Is(err, ErrMisplacedWord)
}

// isLateNote reports whether the note of a time in parts comes after other
// clauses: "at minutes 0, 15, 30, and 45 past the hour on Monday (every 15
// minutes)".
func (r *reader) isLateNote() bool {
	return r.phrase.times != nil && !r.noted
}

// list reads one or more items with commas or "and" between them. read reads
// an item, or reports false if there is none.
func (r *reader) list(read func() (bool, error)) error {
	mark := len(r.words) // a list has an item, so a missing one is an error
	for {
		ok, err := read()
		if err != nil {
			return err
		}
		if !ok && mark < len(r.words) && r.pos < len(r.words) {
			r.pos = mark // the "and" is not part of the list
			return nil
		}
		if !ok {
			return r.unexpected()
		}
		mark = r.pos
		comma, and := r.take(","), r.take("and")
		if !comma && !and {
			return nil
		}
	}
}

// times reads the times after "at".
func (r *reader) times() error {
	start := r.pos
	if err := r.list(r.time); err != nil {
		return err
	}
	if r.half && r.bare.n > 0 {
		return r.bareError(r.bare) // "5:00 and 6:00 pm"
	}
	if _, again := r.clauses[clauseTime]; again {
		return nil // addClause reports a second time
	}
	if second, minute, _, ok := r.clockFields(); !ok {
		s := r.since(start)
		return oneError(r.text, s, ErrNoCronForm, "%q needs more than one schedule, because the %s differ",
			r.at(s), differing(second, minute))
	}
	return nil
}

// differing names the fields, of the seconds and minutes fields given, that
// have more than one value. A spec runs at each of them in each hour.
func differing(second, minute string) string {
	switch {
	case !strings.Contains(minute, ","):
		return "seconds"
	case !strings.Contains(second, ","):
		return "minutes"
	default:
		return "minutes and seconds"
	}
}

var clockPattern = regexp.MustCompile(`^(\d{1,2})(?::(\d\d)(?::(\d\d))?)?(am|pm)?$`)

// time reads a time, such as "9:30 am", "17:30" or "noon".
func (r *reader) time() (bool, error) {
	switch w := r.next(0); {
	case r.take("noon"):
		r.clocks = append(r.clocks, clock{hour: 12})
		return true, nil
	case r.take("midnight"):
		r.clocks = append(r.clocks, clock{})
		return true, nil
	case w == "" || w[0] < '0' || w[0] > '9' || ordinalPattern.MatchString(w):
		return false, nil
	}
	c, s, half, err := r.clockAt("a time")
	if err != nil {
		return false, err
	}
	r.noteHalf(c, s, half)
	r.clocks = append(r.clocks, c)
	return true, nil
}

// clockAt reads the clock time at the next word, and "am" or "pm" behind it,
// and returns the time, its words and whether it has "am" or "pm". what names
// it in the error for one that is not a time. A time with neither minutes nor
// "am" or "pm", "9", could be one of two.
func (r *reader) clockAt(what string) (clock, span, bool, error) {
	start := r.pos
	m := clockPattern.FindStringSubmatch(r.next(0))
	r.pos++
	half := r.takeAny("am", "pm")
	s := r.since(start)
	c, ok := parseClock(m, half)
	switch {
	case !ok:
		return clock{}, s, false, oneError(r.text, s, ErrTimeInvalid, "%q is not %s", r.at(s), what)
	case m[4] == "" && half == "" && m[2] == "":
		return clock{}, s, false, r.bareError(s)
	}
	return c, s, m[4] != "" || half != "", nil
}

// noteHalf notes whether the time c at s has "am" or "pm", and the first time
// without them that could be in the morning or in the evening, "5:00". Beside
// a time with "am" or "pm", such a time is one of two.
func (r *reader) noteHalf(c clock, s span, half bool) {
	switch {
	case half:
		r.half = true
	case c.isTwelve() && r.bare.n == 0:
		r.bare = s
	}
}

// bareError returns the error for a time, at s, that could be one of two.
func (r *reader) bareError(s span) error {
	return oneError(r.text, s, ErrTimeInvalid,
		"%q could be in the morning or in the evening, write \"%[1]s am\" or \"%[1]s pm\"", r.at(s))
}

// parseClock returns the time for a match of clockPattern and a half of the
// day, "am" or "pm", behind it, if there is such a time.
func parseClock(m []string, half string) (clock, bool) {
	if len(m) == 0 || m[4] != "" && half != "" {
		return clock{}, false
	}
	half += m[4]
	c := clock{number(m[1]), number(m[2]), number(m[3])}
	if c.minute > 59 || c.second > 59 {
		return clock{}, false
	}
	if half == "" {
		return c, c.hour <= 23 && (m[2] != "" || c.hour >= 1 && c.hour <= 12)
	}
	if c.hour < 1 || c.hour > 12 {
		return clock{}, false
	}
	c.hour %= 12
	if half == "pm" {
		c.hour += 12
	}
	return c, true
}

// number returns the number that s, which has only digits, stands for. It
// returns 0 for no digits and a large number for too many.
func number(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return math.MaxInt
	}
	return n
}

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
	if *to != "" {
		*to += ","
	}
	*to += text
	r.items = append(r.items, item{field, text, r.since(start)})
}

// days reads a choice of days.
func (r *reader) days() error {
	every := r.take(wordEvery)
	on := !every && r.take("on")
	start := r.pos
	switch {
	case every && r.take("day"), !every && !on && r.take("daily"):
		return nil
	case r.takeAny("weekday", "weekdays") != "":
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
	the := r.take("the")
	start := r.pos
	nth := slices.Index(ordinals, r.next(0)) + 1
	day, isDay := dayNumber(r.next(1))
	var err error
	switch {
	case the && r.take("weekday", "nearest", "the"):
		var ok bool
		if ok, err = r.ordinal("W", start); err == nil && !ok {
			err = r.unexpected()
		}
	case nth > 0 && isDay:
		r.pos += 2
		r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#"+strconv.Itoa(nth), start)
	case r.next(0) == "last" && isDay:
		r.pos += 2
		r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#L", start)
	default:
		err = r.list(r.monthDay)
	}
	if err != nil || !r.take("of") {
		return err
	}
	r.takeAny("the", wordEvery)
	if !r.take("month") {
		return r.unexpected()
	}
	return nil
}

// monthDay reads a day of the month.
func (r *reader) monthDay() (bool, error) {
	mark := r.pos
	r.take("the")
	start := r.pos
	var text string
	switch {
	case r.take("first", "day"):
		text = "1"
	case r.take("last", "day"):
		text = "L"
	case r.take("last", "weekday"):
		text = "LW"
	default:
		ok, err := r.ordinal("", start)
		if !ok {
			r.pos = mark
		}
		return ok, err
	}
	r.addItem(fieldDom, &r.dom, text, start)
	return true, nil
}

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

// ordinal reads a day of the month such as "15th", and adds it with suffix as
// the words from start on.
func (r *reader) ordinal(suffix string, start int) (bool, error) {
	day, ok := ordinalNumber(r.next(0))
	if !ok {
		return false, nil
	}
	r.pos++
	if day < 1 || day > 31 {
		return false, &cron.ParseErrors{limitError(r.text, r.words[r.pos-1].at, fieldDom, 1, 31)}
	}
	r.addItem(fieldDom, &r.dom, strconv.Itoa(day)+suffix, start)
	return true, nil
}

var (
	ordinals = []string{"first", "second", "third", "fourth", "fifth"}
	dayNames = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	months   = []string{
		"January", "February", "March", "April", "May", "June", "July",
		"August", "September", "October", "November", "December",
	}
)

// dayNumber returns the number of a day of the week in a cron spec.
func dayNumber(name string) (int, bool) {
	if len(name) > len("sun") {
		name = strings.TrimSuffix(name, "s")
	}
	return nameIndex(dayNames, name)
}

// monthNumber returns the number of a month.
func monthNumber(name string) (int, bool) {
	i, ok := nameIndex(months, name)
	return i + 1, ok
}

// nameIndex returns the index of name, in full or cut to three letters.
func nameIndex(names []string, name string) (int, bool) {
	i := slices.IndexFunc(names, func(full string) bool {
		full = strings.ToLower(full)
		return name == full || name == full[:3]
	})
	return i, i >= 0
}

// words that mean something in a schedule, besides names.
var knownWords = []string{
	"and", "at", "am", "daily", "each", "epoch", wordEvery, wordFrom, "in", "last", "midnight", "nearest", "noon", "of",
	"on", "other", "over", "past", "pm", "scheduling", "started", wordStarting, "the", "through", "thru", "time", "to", "top",
	"unix", wordUTC, wordGMT, "weekday", "weekdays", "weekend", "weekends", "when", wordDuring,
	wordWith, wordWithin, wordFor, ",", "(", ")", ";",
}

// suggestions are the words that a misspelled word is compared with.
var suggestions = slices.Concat(knownWords, ordinals, dayNames, months, units, plurals(units), slices.Sorted(maps.Keys(adverbs)))

// plurals returns names with an s behind each.
func plurals(names []string) []string {
	list := make([]string, len(names))
	for i, name := range names {
		list[i] = name + "s"
	}
	return list
}

// isKnown reports whether a word can be in a schedule.
func isKnown(low string) bool {
	_, day := dayNumber(low)
	_, month := monthNumber(low)
	_, unit := unitName(low)
	_, ordinal := ordinalNumber(low)
	return day || month || unit || adverbs[low] != "" || slices.Contains(knownWords, low) || slices.Contains(ordinals, low) ||
		ordinal || clockPattern.MatchString(low)
}
