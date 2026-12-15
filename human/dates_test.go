// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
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
		{"on the 11th thru 13th and 22nd of the month", "0 0 11-13,22 * *"},
		{"on the 1st, 3rd, 5th, … 31st of the month", "0 0 1-31/2 * *"},
		{"on the 2nd, 4th, 6th, ... 30th and the last day of the month", "0 0 2-30/2,L * *"},
		{"on the 1st, 3rd, 5th, … 15th and 20th of the month", "0 0 1-15/2,20 * *"},
		{"on the 1st thru 7th and last day of the month", "0 0 1-7,L * *"},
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
		{"on the 1st thru 32nd", cron.ErrOutOfRange, "32nd"},
		{"31 days before the last day", cron.ErrOutOfRange, "31"},
		{"0 days before the last day", cron.ErrOutOfRange, "0"},
		{"on the 1st thru", human.ErrMissingWord, "thru"},
		{"every 3 days before the last day of the month", human.ErrMisplacedWord, "before"},
		{"on the 3 days before the last day", human.ErrMisplacedWord, "3"}, // each of the 3, or one day
		{"on the 1st and the the last day", human.ErrMisplacedWord, "and"},
		{"on the the weekday nearest the 15th", human.ErrMisplacedWord, "the"},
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
