// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestMonthDays verifies every form of the days of the month, as descriptions
// give them.
func TestMonthDays(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"on the 1st thru 7th of the month", "0 0 1-7 * *"},
		{"on the 25th to 5th", "0 0 25-5 * *"},
		{"monthly on the 25th thru 5th", "0 0 25-5 * *"},
		{"on the 25th thru 5th of the month when it falls on Friday", "0 0 25-5 * 5"},
		{"on the 1st thru 5th and 25th thru 31st of the month in January", "0 0 1-5,25-31 1 *"},
		{"in November thru February in year 2027", "0 0 * 11-2 * 2027"},
		{"on the 11th thru 13th and 22nd of the month", "0 0 11-13,22 * *"},
		{"on the 1st, 3rd, 5th, … 31st of the month", "0 0 1-31/2 * *"},
		{"on the 2nd, 4th, 6th, ... 30th and the last day of the month", "0 0 2-30/2,L * *"},
		{"on the 1st, 3rd, 5th, … 15th and 20th of the month", "0 0 1-15/2,20 * *"},
		{"on the 1st thru 7th and last day of the month", "0 0 1-7,L * *"},
		// an ellipsis that carries on the days from "the" on, not what is in front
		{"on the weekday nearest the 3rd, the 4th, 6th, 8th, … 30th, and the last day of the month", "0 0 3W,4-30/2,L * *"},
		{"on the 1st, the weekday nearest the 3rd, the 5th, the 7th, 9th, … 31st", "0 0 1,3W,5-31/2 * *"},
		{"on the 1st and the weekday nearest the 15th of the month", "0 0 1,15W * *"},
		{
			"on the 3rd and last day, the weekday nearest the 15th, the last weekday, and 2 days before the last day of the month",
			"0 0 3,L,15W,LW,L-2 * *",
		},
		{"3 days before the last day of the month", "0 0 L-3 * *"},
		{"at noon, 3 days before the last day of the month", "0 12 L-3 * *"},
		{
			"1 day before the last day, 2 days before the last day, and 3 days before the last day of the month",
			"0 0 L-1,L-2,L-3 * *",
		},
		{"every second 3 days before the last day of the month", "* * * L-3 * *"},
		{"monthly 3 days before the last day", "0 0 L-3 * *"},
		{"on the the last day", "0 0 L * *"}, // a slip that does no harm
		// a number of days after a list of minutes or a range of hours
		{"at minutes 0 and 30, 3 days before the last day of the month", "0,30 * L-3 * *"},
		{"every minute from 9 am thru 5:59 pm, 3 days before the last day of the month", "* 9-17 L-3 * *"},
	})
}

// TestMonthDayErrors verifies the errors in a choice of days of the month.
func TestMonthDayErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"on the 1st, 3rd, 6th, … 31st", human.ErrMisplacedWord, "1st, 3rd, 6th, … 31st"},
		{"on the 1st, 3rd, 5th, … 30th", human.ErrMisplacedWord, "1st, 3rd, 5th, … 30th"},
		{"on the last day, 1st, 3rd, … 31st", human.ErrMisplacedWord, "last day, 1st, 3rd, … 31st"},
		{"on the weekday nearest the 3rd, 4th, 6th, … 30th", human.ErrMisplacedWord, "weekday nearest the 3rd, 4th, 6th, … 30th"},
		{"on the weekday nearest the 3rd, the 4th, 6th, 9th, … 30th", human.ErrMisplacedWord, "4th, 6th, 9th, … 30th"},
		{"on the 1st, 3rd, the last day, 5th, … 31st", human.ErrMisplacedWord, "1st, 3rd, the last day, 5th, … 31st"},
		{"on the 1st thru 32nd", cron.ErrOutOfRange, "32nd"},
		// a range past the end of the month beside months or years
		{"on the 25th thru 5th of the month in January", human.ErrNoCronForm, "25th thru 5th"},
		{"in January thru March on the 25th thru 5th", human.ErrNoCronForm, "25th thru 5th"},
		{"on the 25th thru 5th of the month in year 2027", human.ErrNoCronForm, "25th thru 5th"},
		{"at 9 am on the 10th and the 25th thru 5th in January", human.ErrNoCronForm, "25th thru 5th"},
		{"every 2 months on the 25th thru 5th", human.ErrNoCronForm, "25th thru 5th"},
		{"yearly on the 25th thru 5th in June", human.ErrNoCronForm, "25th thru 5th"},
		{"31 days before the last day", cron.ErrOutOfRange, "31"},
		{"0 days before the last day", cron.ErrOutOfRange, "0"},
		{"on the 1st thru", human.ErrMissingWord, "thru"},
		{"every 3 days before the last day of the month", human.ErrMisplacedWord, "before"},
		{"on the 3 days before the last day", human.ErrMisplacedWord, "3"}, // each of the 3, or one day
		{"on the 1st and the the last day", human.ErrMisplacedWord, "and"},
		{"on the the weekday nearest the 15th", human.ErrMisplacedWord, "the"},
		{"on the the third Friday", human.ErrMisplacedWord, "the"},
		// an ellipsis behind a missing comma, after a time and after days
		{"at minutes 0, 5, 10 … 55 past the hour", human.ErrUnknownWord, "…"},
		{"on the 1st, 3rd, 5th … 31st", human.ErrUnknownWord, "…"},
	})
	// an error of the wrapped parser, at the words of the one day it is about
	checkErrors(t, cron.MustNewParser(standardFields|cron.DomL), []errorTest{
		{"on the 1st, 3rd, 5th, … 31st and the weekday nearest the 15th", cron.ErrOptionRequired, "weekday nearest the 15th"},
	})
	checkErrors(t, cron.MustNewParser(standardFields|cron.DomW), []errorTest{
		{"on the 1st thru 7th and 3 days before the last day", cron.ErrOptionRequired, "3 days before the last day"},
	})
	text := en("31 days before the last day")
	_, err := human.New(cron.FullParser()).Parse(text)
	if e := parseError(t, text, err); e.Min != 1 || e.Max != 30 {
		t.Errorf("%q: got the limits %d and %d, want 1 and 30", text, e.Min, e.Max)
	}
}

// TestWeekDays verifies lists of days of the week, each day or counted ones.
func TestWeekDays(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"on Monday and the third Friday", "0 0 * * 1,5#3"},
		{"on Monday thru Friday and the second Sunday", "0 0 * * 1-5,0#2"},
		{"on the third Friday", "0 0 * * 5#3"},
		{"on the first Monday, the third Monday, and the last Friday of the month", "0 0 * * 1#1,1#3,5#L"},
		{"at 9 am on Friday thru Friday", "0 9 * * 5-5"},
		{"every Monday and the second Friday", "0 0 * * 1,5#2"},
		{"every Monday, Wednesday, and the last Friday of the month", "0 0 * * 1,3,5#L"},
		{"on Monday and third Friday", "0 0 * * 1,5#3"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"on the first Monday and Friday", human.ErrMisplacedWord, "and"}, // the first Friday, or each?
		{"on any Monday", human.ErrMisplacedWord, "any"},
		{"on Monday and the third", human.ErrMisplacedWord, "and"},
		{"on the third Friday and Monday of the month", human.ErrMisplacedWord, "and"},
		{"on Monday of the month", human.ErrMisplacedWord, "of"},
		// "every" also says "every second Friday", every other week
		{"every Monday and second Friday", human.ErrMisplacedWord, "and"},
		{"every Monday, second Friday", human.ErrMisplacedWord, "second Friday"},
		{"every Monday, Wednesday and third Friday", human.ErrMisplacedWord, "and"},
		{"every Monday and last Friday", human.ErrMisplacedWord, "and"},
		{"every Monday, the second Friday, and third Saturday", human.ErrMisplacedWord, "and"},
	})
}

// joinedTest is a text with both choices of days, and for each way a parser
// joins the two day fields the cron spec it stands for, or the kind of error.
type joinedTest struct{ text, both, either, stepWildcard string }

// joinedTests has the rows of TestJoinedDays.
var joinedTests = []joinedTest{
	{"on the 13th of the month when it falls on Friday", "0 0 13 * 5", noCronForm, noCronForm},
	{"on the last day of the month when it falls on the fourth Monday", "0 0 L * 1#4", noCronForm, noCronForm},
	{"on the 1st of the month or on any Monday", needsOption, "0 0 1 * 1", "0 0 1 * 1"},
	{"on the 13th of the month or on any Monday and any last Friday", needsOption, "0 0 13 * 1,5#L", "0 0 13 * 1,5#L"},
	{"on the weekday nearest the 15th or on any Friday", needsOption, "0 0 15W * 5", "0 0 15W * 5"},
	{"on the 1st, 3rd, 5th, … 31st of the month when it falls on Monday", "0 0 1-31/2 * 1", noCronForm, "0 0 */2 * 1"},
	{
		"on the 1st, 3rd, 5th, … 31st and the last day of the month when it falls on Monday",
		"0 0 1-31/2,L * 1", noCronForm, "0 0 */2,L * 1",
	},
	{
		"on the 1st of the month when it falls on Sunday, Tuesday, Thursday, Saturday, and the third Friday",
		"0 0 1 * 0,2,4,6,5#3", noCronForm, "0 0 1 * */2,5#3",
	},
	{"on the 1st of the month when it falls on Sunday", "0 0 1 * 0", noCronForm, "0 0 1 * */7"},
	{"on the 1st, 3rd, 5th, … 31st of the month or on any Monday", needsOption, "0 0 1-31/2 * 1", "0 0 1-31/2 * 1"},
	// a star step in place of several items, or none that has just these days
	{"on the last day, 17th, and 1st when it falls on Monday", "0 0 L,17,1 * 1", noCronForm, "0 0 */16,L * 1"},
	{"on the 1st when it falls on Monday", "0 0 1 * 1", noCronForm, noCronForm},
	{"on the 1st and 16th when it falls on Monday", "0 0 1,16 * 1", noCronForm, noCronForm},
	{"on the 2nd, 4th, 6th, … 30th when it falls on Monday", "0 0 2-30/2 * 1", noCronForm, noCronForm},
	{"on the 13th when it falls on Friday thru Thursday", "0 0 13 * 5-4", noCronForm, "0 0 13 * */1"},
	{"on the last day when it falls on Saturday thru Sunday", "0 0 L * 6-0", noCronForm, "0 0 L * */6"},
	// a star step joined with other days
	{"on the 1st of the month when it falls on Sunday, Monday, and Friday", "0 0 1 * 0,1,5", noCronForm, "0 0 1 * */5,1"},
	{"on the 1st, 17th, and 20th of the month when it falls on Monday", "0 0 1,17,20 * 1", noCronForm, "0 0 */16,20 * 1"},
	{
		"on the 1st, 17th, and 20th and the last weekday of the month when it falls on Monday",
		"0 0 1,17,20,LW * 1", noCronForm, "0 0 */16,20,LW * 1",
	},
	{
		"on the 1st, 5th, 9th, 13th, 17th, 21st, 25th, 27th, and 29th and the last weekday of the month when it falls on Friday",
		"0 0 1,5,9,13,17,21,25,27,29,LW * 5", noCronForm, "0 0 */4,27,LW * 5",
	},
	{
		"on the 28th thru 30th of the month when it falls on Sunday thru Tuesday and Thursday thru Saturday",
		"0 0 28-30 * 0-2,4-6", noCronForm, "0 0 28-30 * */2,1,5",
	},
	{"on the 1st, 5th, and 9th of the month when it falls on Monday", "0 0 1,5,9 * 1", noCronForm, noCronForm},
}

// The kinds of error in joinedTests.
const (
	noCronForm  = string(human.ErrNoCronForm)
	needsOption = string(cron.ErrOptionRequired)
)

// TestJoinedDays verifies days of the month with days of the week. A parser
// runs on the days that are in both or in either, so a text that says the
// other one is an error.
func TestJoinedDays(t *testing.T) {
	t.Parallel()
	for _, tt := range joinedTests {
		checkJoined(t, 0, tt.text, tt.both)
		checkJoined(t, cron.DowOrDom, tt.text, tt.either)
		checkJoined(t, cron.DowOrDom|cron.StepWildcard, tt.text, tt.stepWildcard)
	}
}

// TestJoinedDaysLenientSteps verifies the star step "*/31", only the 1st, for a
// parser that takes a step past the end of the month.
func TestJoinedDaysLenientSteps(t *testing.T) {
	t.Parallel()
	const options = cron.DowOrDom | cron.StepWildcard | cron.LenientSteps
	checkJoined(t, options, "on the 1st when it falls on Monday", "0 0 */31 * 1")
	checkJoined(t, options, "on the 1st and 16th when it falls on Monday", "0 0 */31,16 * 1")
	checkJoined(t, options, "on the 13th when it falls on Friday", noCronForm)
}

// TestJoinedDaysLayouts verifies that New finds out how a parser joins the
// days also where its specs have more than the five standard fields.
func TestJoinedDaysLayouts(t *testing.T) {
	t.Parallel()
	const both, either = "on the 13th of the month when it falls on Friday", "on the 1st of the month or on any Monday"
	for _, tt := range []struct {
		options      cron.ParseOption
		both, either string
	}{
		{cron.Second, "0 0 0 13 * 5", needsOption},
		{cron.Second | cron.DowOrDom, noCronForm, "0 0 0 1 * 1"},
		{cron.Year, "0 0 13 * 5 *", needsOption},
		{cron.Year | cron.DowOrDom, noCronForm, "0 0 1 * 1 *"},
	} {
		checkJoined(t, tt.options, both, tt.both)
		checkJoined(t, tt.options, either, tt.either)
	}
}

// checkJoined verifies that text stands for the spec want in a parser with
// options, or gives the kind of error want at the words of the second choice.
func checkJoined(t *testing.T, options cron.ParseOption, text, want string) {
	t.Helper()
	p := cron.MustNewParser(standardFields | cron.Extended | options)
	var missing []string
	switch want {
	case needsOption:
		missing = []string{"DowOrDom"}
	case noCronForm:
	default:
		checkSpecs(t, p, []specTest{{text, want}})
		return
	}
	second := text[max(strings.Index(text, "when it falls on"), strings.Index(text, "or on")):]
	checkErrors(t, p, []errorTest{{text, cron.ParseKindError(want), second}})
	_, err := human.New(p).Parse(en(text))
	if e := parseError(t, text, err); !slices.Equal(e.Options, missing) {
		t.Errorf("%q: got the options %q, want %q", text, e.Options, missing)
	}
}

// TestJoinedDaysBesideClauses verifies that a joined choice of days is one
// clause, with others on either side, and the words that don't fit in it.
func TestJoinedDaysBesideClauses(t *testing.T) {
	t.Parallel()
	p := cron.MustNewParser(standardFields | cron.Extended | cron.DowOrDom)
	checkSpecs(t, p, []specTest{
		{"at noon on the 1st or on any Monday thru Friday in June", "0 12 1 6 1-5"},
		{"3 days before the last day or on the third Friday of the month, at noon", "0 12 L-3 * 5#3"},
		{"on the 1st or on any third Friday and any Monday", "0 0 1 * 5#3,1"},
	})
	checkErrors(t, p, []errorTest{
		{"on the 1st or 15th", human.ErrMisplacedWord, "or"},
		{"on the 1st or on any", human.ErrMissingWord, "any"},
		{"on the 1st or on any weekday", human.ErrMisplacedWord, "weekday"},
		{"on the 1st or on any the third Friday", human.ErrMisplacedWord, "the"},
		{"on the 1st when it falls", human.ErrMissingWord, "falls"},
		{"on the 1st when it falls on any Friday", human.ErrMisplacedWord, "any"},
		{"on the 1st when it falls on Friday or on any Monday", human.ErrMisplacedWord, "or"},
		{"on Monday or on any Friday", human.ErrMisplacedWord, "or"},
		{"on the 1st or on any Monday on Friday", human.ErrMisplacedWord, "on Friday"},
	})
	text := en("on the 13th when it falls on Friday")
	_, err := human.New(p).Parse(text)
	want := `"when it falls on Friday" has no cron spec for this parser: with DowOrDom, it runs on the days that match either choice`
	if got := parseError(t, text, err).Message(); got != want {
		t.Errorf("%q:\n got %s\nwant %s", text, got, want)
	}
}

// TestYears verifies a choice of years, as descriptions give it.
func TestYears(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"at 9 am in year 2027", "0 9 * * * 2027"},
		{"on the 1st of the month in January in years 2026 thru 2028", "0 0 1 1 * 2026-2028"},
		{"in years 2026 and 2030", "0 0 * * * 2026,2030"},
		{"in years 2026, 2028, 2030, … 2098", "0 0 * * * 2026-2098/2"},
		{"every 5 minutes in year 2027", "*/5 * * * * 2027"},
		{"yearly in year 2027", "0 0 1 1 * 2027"},
		{"in year 2027, 3 days before the last day of the month", "0 0 L-3 * * 2027"},
		{"in years 2026, 2027, 3 days before the last day of the month", "0 0 L-3 * * 2026,2027"},
		{"at 9:00:30 am in year 2027", "30 0 9 * * * 2027"},
		// a year that stays a run, and one that is the least a parser takes
		{"in years 2026, 2027, 2028, … 2100", "0 0 * * * 2026-2100"},
		{"in year 100", "0 0 * * * 100"},
		{"in years 100 thru 2027", "0 0 * * * 100-2027"},
	})
}

// TestYearLayouts verifies that a year goes where the parser wants it.
func TestYearLayouts(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		options cron.ParseOption
		want    string // at 9 am in year 2027
	}{
		{cron.Year, "0 9 * * * 2027"},
		{cron.YearOptional, "0 9 * * * 2027"},
		{cron.SecondOptional | cron.Year, "0 9 * * * 2027"},
		{cron.SecondOptional | cron.YearOptional, "0 9 * * * 2027"},
		{cron.Second | cron.Year, "0 0 9 * * * 2027"},
		{cron.Second | cron.YearOptional, "0 0 9 * * * 2027"},
	} {
		p := cron.MustNewParser(standardFields | tt.options)
		checkSpecs(t, p, []specTest{{"at 9 am in year 2027", tt.want}})
	}
	// a text without a year gives the spec it did before
	for _, tt := range []struct {
		options cron.ParseOption
		want    string // at 9 am
	}{
		{cron.Year, "0 9 * * * *"},
		{cron.YearOptional, "0 9 * * *"},
		{cron.SecondOptional | cron.Year, "0 0 9 * * *"},
		{cron.Second | cron.YearOptional, "0 0 9 * * *"},
	} {
		checkSpecs(t, cron.MustNewParser(standardFields|tt.options), []specTest{{"at 9 am", tt.want}})
	}
	// seconds and a year
	checkSpecs(t, cron.MustNewParser(standardFields|cron.SecondOptional|cron.Year), []specTest{
		{"at 9:00:30 am in year 2027", "30 0 9 * * * 2027"},
	})
}

// TestYearErrors verifies the errors in a choice of years.
func TestYearErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"in years 2028 thru 2026", cron.ErrReversedRange, "2028 thru 2026"},
		{"in years 2024 and 2028 thru 2026", cron.ErrReversedRange, "2028 thru 2026"},
		{"in years 2028 thru 2026 (every 2 years)", cron.ErrReversedRange, "2028 thru 2026"}, // not the note
		{"every 2 days in year 2027", human.ErrMisplacedWord, "in year 2027"},
		{"every 7 minutes from Unix epoch in year 2027", human.ErrMisplacedWord, "in year 2027"},
		{"every 2 days at 9 am in year 2027", human.ErrMisplacedWord, "in year 2027"},
		{"every minute from 5 pm thru 9:59 am in year 2027", human.ErrNoCronForm, "5 pm thru 9:59 am"},
		{"in year 5", cron.ErrOutOfRange, "5"},
		{"in years 5 thru 2027", cron.ErrOutOfRange, "5"},
		{"in year 99", cron.ErrOutOfRange, "99"},
		{"in years 2026 thru 99", cron.ErrOutOfRange, "99"},
		{"in years 99, 2028, 2030, … 2098", cron.ErrOutOfRange, "99"},
		{"in years 2026, 2028, 2030, … 99", cron.ErrOutOfRange, "99"},
		{"in year 2147483648", cron.ErrOutOfRange, "2147483648"},
		{"in year 99999999999999999999", cron.ErrOutOfRange, "99999999999999999999"},
		{"in year", human.ErrMissingWord, "year"},
		{"in years 2026 and", human.ErrMissingWord, "and"},
		{"in year 2026 and 2030", human.ErrMisplacedWord, "and"},
		{"in year 2026 in year 2027", human.ErrMisplacedWord, "in year 2027"},
		{"in years 2026, 2028, 2031, … 2098", human.ErrMisplacedWord, "2026, 2028, 2031, … 2098"},
	})
	for _, text := range []string{"in year 5", "in years 5 thru 2027", "in year 99"} {
		_, err := human.New(cron.FullParser()).Parse(en(text))
		if e := parseError(t, text, err); e.Min != 100 || e.Max != cron.YearMax {
			t.Errorf("%q: got the limits %d and %d, want 100 and %d", text, e.Min, e.Max, cron.YearMax)
		}
	}
	// the standard parser has no year
	text := en("in year 2027")
	_, err := human.New(cron.StandardParser()).Parse(text)
	e := parseError(t, text, err)
	if !errors.Is(err, cron.ErrOptionRequired) || e.Got != "in year 2027" || !slices.Equal(e.Options, []string{"Year", "YearOptional"}) {
		t.Errorf("%q: got %q at %q with the options %q", text, err, e.Got, e.Options)
	}
	// seconds are reported first, for a parser that lacks both
	text = en("at 9:00:30 am in year 2027")
	_, err = human.New(cron.StandardParser()).Parse(text)
	if e := parseError(t, text, err); !slices.Equal(e.Options, []string{"Second", "SecondOptional"}) {
		t.Errorf("%q: got the options %q", text, e.Options)
	}
	// a parser with seconds but no year
	_, err = human.New(cron.MustNewParser(standardFields | cron.Second)).Parse(text)
	if e := parseError(t, text, err); !slices.Equal(e.Options, []string{"Year", "YearOptional"}) {
		t.Errorf("%q: got the options %q", text, e.Options)
	}
}

// TestHugeYears verifies that years are kept as ranges: reading a range up to
// the largest year takes little memory, and is an error. It does not run in
// parallel, as the memory it measures is the whole process's. The limit leaves
// room for what else allocates: the years one by one would take gigabytes.
func TestHugeYears(t *testing.T) {
	p := human.New(cron.FullParser())
	for _, text := range []string{"in years 2026 thru 2147483647", "in years 2026, 2027, 2028, … 2147483647"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err := p.Parse(en(text))
		runtime.ReadMemStats(&after)
		if !errors.Is(err, cron.ErrTooManyValues) {
			t.Errorf("Parse(%q): got %v, want the kind %s", text, err, cron.ErrTooManyValues)
		}
		if used := after.TotalAlloc - before.TotalAlloc; used > 64<<20 {
			t.Errorf("Parse(%q) allocated %d bytes, want at most 64 MiB", text, used)
		}
	}
}

// TestDateNotes verifies the notes on an interval of days or years.
func TestDateNotes(t *testing.T) {
	t.Parallel()
	const days, years = "on the 1st, 3rd, 5th, … 31st of the month", "in years 2026, 2028, 2030, … 2098"
	checkSpecs(t, cron.FullParser(), []specTest{
		{days + " (every 2 days, starting over each month)", "0 0 1-31/2 * *"},
		{
			"at minutes 0, 7, 14, … 56 past the hour " + days +
				" (every 7 minutes, starting over each hour; every 2 days, starting over each month)",
			"*/7 * 1-31/2 * *",
		},
		{"on the 1st, 3rd, 5th, … 31st and the last day of the month (every 2 days)", "0 0 1-31/2,L * *"},
		{years + " (every 2 years)", "0 0 * * * 2026-2098/2"},
		{"in years 2026, 2028, and 2030 (every 2 years)", "0 0 * * * 2026,2028,2030"},
		{"in years 2030, 2026, and 2028 (every 2 years)", "0 0 * * * 2030,2026,2028"},
		{"in years 2026 thru 2028 (every year)", "0 0 * * * 2026-2028"},
		// ranges and years that follow each other
		{"in years 2026 thru 2028 and 2029 thru 2030 (every year)", "0 0 * * * 2026-2028,2029-2030"},
		{"in years 2029 thru 2031, 2026 thru 2029, and 2032 (every year)", "0 0 * * * 2029-2031,2026-2029,2032"},
		{days + " " + years + " (every 2 days; every 2 years)", "0 0 1-31/2 * * 2026-2098/2"},
		// a note in front of other clauses
		{days + " (every 2 days) at noon New York time", "CRON_TZ=America/New_York 0 12 1-31/2 * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{days + " (every 3 days)", human.ErrNoteMismatch, "every 3 days"},
		{years + " (every 3 years)", human.ErrNoteMismatch, "every 3 years"},
		{"in years 2026, 2028, and 2031 (every 2 years)", human.ErrNoteMismatch, "every 2 years"},
		{"in years 2026 thru 2028 and 2030 thru 2031 (every year)", human.ErrNoteMismatch, "every year"},
		{"in years 2026 thru 2028 and 2030 (every 2 years)", human.ErrNoteMismatch, "every 2 years"},
		{"in year 2026 (every year)", human.ErrNoteMismatch, "every year"},
		{"at 9 am (every 2 days)", human.ErrMisplacedWord, "("},
		{"on the last day of the month (every 2 days)", human.ErrMisplacedWord, "("},
		{days + " (every 2 years)", human.ErrMisplacedWord, "years"},
		{days + " (every 2 minutes)", human.ErrMisplacedWord, "minutes"},
		{days + " (every 2 days, starting over each year)", human.ErrMisplacedWord, "year"},
		// nothing starts over behind a year
		{years + " (every 2 years, starting over each month)", human.ErrMisplacedWord, "month"},
		{years + " (every 2 years, starting over each", human.ErrMissingWord, "each"},
		// one note a text
		{days + " (every 2 days) (every 2 days)", human.ErrMisplacedWord, "("},
		{days + " (every 2 days) at minutes 0, 7, 14, … 56 past the hour (every 7 minutes)", human.ErrMisplacedWord, "("},
	})
	// a wide range of years is compared as a range
	checkErrors(t, cron.FullParser(), []errorTest{
		{"in years 2026 thru 2147483647 (every 2 years)", human.ErrNoteMismatch, "every 2 years"},
	})
}

// TestShortMonths verifies the clauses about days that some months lack.
func TestShortMonths(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"on the 31st of the month; the 31st runs only in months that have one", "0 0 31 * *"},
		{"on the 30th and 31st of the month; the 30th and 31st run only in months that have them", "0 0 30,31 * *"},
		{"on the 25th thru 5th; the 29th, 30th, and 31st run only in months that have them", "0 0 25-5 * *"},
		{"on the weekday nearest the 31st; the 31st runs only in months that have one", "0 0 31W * *"},
		{"30 days before the last day of the month; it runs only in months of 31 days", "0 0 L-30 * *"},
		{
			"on the 29th and 28 days before the last day of the month; the 29th runs only in months that have one; " +
				"28 days before the last day runs only in months of 29 days or more",
			"0 0 29,L-28 * *",
		},
		{"29 days before the last day when it falls on Friday; it runs only in months of 30 days or more", "0 0 L-29 * 5"},
		// a clause about some of the days, and clauses behind it
		{"on the 30th and 31st of the month; the 31st runs only in months that have one", "0 0 30,31 * *"},
		{"on the 31st; the 31st runs only in months that have one, at noon", "0 12 31 * *"},
	})
	either := cron.MustNewParser(standardFields | cron.Extended | cron.DowOrDom)
	checkSpecs(t, either, []specTest{{
		"30 days before the last day or on any Friday; 30 days before the last day runs only in months of 31 days",
		"0 0 L-30 * 5",
	}})
	checkErrors(t, either, []errorTest{
		{"30 days before the last day or on any Friday; it runs only in months of 31 days", human.ErrNoteMismatch, "it"},
	})
}

// TestShortMonthErrors verifies that a clause about days that some months lack
// has to be true for the days of the text.
func TestShortMonthErrors(t *testing.T) {
	t.Parallel()
	const only31 = "on the 31st of the month; "
	const before30 = "30 days before the last day of the month; "
	checkErrors(t, cron.FullParser(), []errorTest{
		{"on the 30th of the month; the 31st runs only in months that have one", human.ErrNoteMismatch, "the 31st"},
		{only31 + "the 30th and 31st run only in months that have them", human.ErrNoteMismatch, "the 30th"},
		{only31 + "the 31st and 30th run only in months that have them", human.ErrNoteMismatch, "30th"},
		{"on the 15th of the month; the 15th runs only in months that have one", human.ErrNoteMismatch, "the 15th"},
		{"on Monday; the 31st runs only in months that have one", human.ErrNoteMismatch, "the 31st"},
		{before30 + "it runs only in months of 30 days or more", human.ErrNoteMismatch, "months of 30 days or more"},
		{before30 + "it runs only in months of 31 days or more", human.ErrNoteMismatch, "months of 31 days or more"},
		{"29 days before the last day; it runs only in months of 30 days", human.ErrNoteMismatch, "months of 30 days"},
		{"3 days before the last day of the month; it runs only in months of 31 days", human.ErrNoteMismatch, "it"},
		{only31 + "it runs only in months of 31 days", human.ErrNoteMismatch, "it"},
		{"on the 1st and 30 days before the last day; it runs only in months of 31 days", human.ErrNoteMismatch, "it"},
		{"on the last day and 30 days before the last day; it runs only in months of 31 days", human.ErrNoteMismatch, "it"},
		{before30 + "29 days before the last day runs only in months of 30 days or more", human.ErrNoteMismatch, "29 days before the last day"},
		{"3 days before the last day; 3 days before the last day runs only in months of 4 days or more", human.ErrNoteMismatch, "3 days before the last day"},
		// one day or several
		{only31 + "the 31st run only in months that have one", human.ErrMisplacedWord, "run"},
		{only31 + "the 31st runs only in months that have them", human.ErrMisplacedWord, "them"},
		{"on the 30th and 31st; the 30th and 31st runs only in months that have them", human.ErrMisplacedWord, "runs"},
		{"on the 30th and 31st; the 30th and 31st run only in months that have one", human.ErrMisplacedWord, "one"},
		{before30 + "it run only in months of 31 days", human.ErrMisplacedWord, "run"},
		// clauses in a wrong place or cut off
		{"at noon; the 31st runs only in months that have one on the 31st of the month", human.ErrMisplacedWord, ";"},
		{"on the 31st; at noon", human.ErrMisplacedWord, ";"},
		{"on the 31st;", human.ErrMisplacedWord, ";"},
		{only31 + "the 31st runs", human.ErrMissingWord, "runs"},
		{only31 + "the 31st and", human.ErrMissingWord, "and"},
		{only31 + "the 32nd runs only in months that have one", cron.ErrOutOfRange, "32nd"},
		{before30 + "31 days before the last day runs only in months of 32 days", cron.ErrOutOfRange, "31"},
		{before30 + "it runs only in years of 31 days", human.ErrMisplacedWord, "years"},
		{before30 + "it runs only in months of 31", human.ErrMissingWord, "31"},
		{before30 + "it runs only in months of", human.ErrMissingWord, "of"},
		{only31 + "the 31st runs only in months that have one at noon; the 31st runs only in months that have one", human.ErrMisplacedWord, "; the 31st runs only in months that have one"},
	})
}
