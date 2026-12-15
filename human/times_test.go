// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestTimeParts verifies a time given in parts, seconds and minutes first, as
// descriptions give it.
func TestTimeParts(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		// inner and minjoin
		{"at 5 seconds within a minute", "5 * * * * *"},
		{"at 5 seconds within every minute", "5 * * * * *"},
		{"at 1 second within a minute", "1 * * * * *"},
		{"at 5 seconds within minute 30 in every hour", "5 30 * * * *"},
		{"at 5 seconds within minute 30", "5 30 * * * *"},
		{"at seconds 0 and 30 within a minute", "0,30 * * * * *"},
		{"at seconds 0 and 30 within minutes 0 and 30 in every hour", "0,30 0,30 * * * *"},
		{"at seconds 0 thru 10 and 50 thru 59 within a minute", "0-10,50-59 * * * * *"},
		{"at seconds 0, 20, and 40 within minute 30 in every hour", "*/20 30 * * * *"},
		{"at seconds 0, 5, 10, 50, and 55 within a minute", "0,5,10,50,55 * * * * *"},
		{"at minutes 0 and 30 past the hour", "0,30 * * * *"},
		{"at minutes 0 and 30", "0,30 * * * *"},
		{"at minutes 0 and 30 in every hour", "0,30 * * * *"},
		{"at minutes 0 thru 10 and 50 thru 59 past the hour", "0-10,50-59 * * * *"},
		{"at minutes 0 thru 10, 15, 30, and 45 past the hour", "0-10,15,30,45 * * * *"},
		{"at minutes 0 thru 29 past the hour", "0-29 * * * *"},
		{"at minutes 0 thru 5 past the hour", "0-5 * * * *"},
		{"at minutes 0, 1, 58, and 59 past the hour", "0,1,58,59 * * * *"},
		{"at minutes 0, 10, 20, 30, 40, and 50 past the hour", "*/10 * * * *"},
		{"at minutes 0, 15, 30, and 45 past the hour", "*/15 * * * *"},
		{"at minutes 0, 2, 4, 6, 8, 10, 50, 52, 54, 56, and 58 past the hour", "0,2,4,6,8,10,50,52,54,56,58 * * * *"},
		{"at minutes 0, 5, 10, 20, 30, 40, and 50 past the hour", "0,5,10,20,30,40,50 * * * *"},
		{"at minutes 0, 7, 15, 30, and 45 past the hour", "0,7,15,30,45 * * * *"},
		{"at minutes 1 thru 7 past the hour", "1-7 * * * *"},
		{"at minutes 10, 20, 30, and 40 past the hour", "10-40/10 * * * *"},
		{"at minutes 5 and 6 past the hour", "5,6 * * * *"},
		{"at minutes 5 thru 59 past the hour", "5-59 * * * *"},
		{"at minutes 5 thru 5 past the hour", "5 * * * *"},
		{"at minutes 50 thru 10 past the hour", "0-10,50-59 * * * *"},
		{"at minutes 0, 15, 30, and 45 past the hour on the 1st of the month", "*/15 * 1 * *"},
		{"every minute in every hour", "* * * * *"},
		// forjoin
		{"every second for minute 0 in every hour", "* 0 * * * *"},
		{"every second for minute 30 in every hour", "* 30 * * * *"},
		{"every second for minute 30", "* 30 * * * *"},
		{"every second for minutes 0 and 30 in every hour", "* 0,30 * * * *"},
		{"every second within minute 30", "* 30 * * * *"},
		{"every second in every hour", "* * * * * *"},
		// secs and top, with "the hour" and "every hour"
		{"at 5 seconds past the top of every hour", "5 0 * * * *"},
		{"at 5 seconds past the top of the hour", "5 0 * * * *"},
		{"at seconds 0 and 30 past the top of every hour", "0,30 0 * * * *"},
		{"at the top of every hour", "0 * * * *"},
		{"at 30 minutes past the hour", "30 * * * *"},
		{"at 30 minutes past every hour", "30 * * * *"},
		// hand-written variants
		{"at minutes 0, 15 and 30 past the hour", "0-30/15 * * * *"},
		{"at minutes 0 through 5 past the hour", "0-5 * * * *"},
		{"at minutes 0 to 5 past the hour", "0-5 * * * *"},
		{"AT MINUTES 0 AND 30 PAST THE HOUR", "0,30 * * * *"},
		{"At 5 Seconds Within Minute 30 In Every Hour", "5 30 * * * *"},
	})
	checkSpecs(t, cron.StandardParser(), []specTest{
		{"at minutes 0 and 30 past the hour", "0,30 * * * *"},
	})
}

// TestTimeNotes verifies the note after a time in parts, which has to agree
// with the lists it is about.
func TestTimeNotes(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 minutes, starting over each hour)", "*/7 * * * *"},
		{"at minutes 0, 7, 14, … 56 past the hour", "*/7 * * * *"},
		{"at minutes 0, 7, 14, ... 56 past the hour", "*/7 * * * *"},
		{"at minutes 0, 7, … 56 past the hour", "*/7 * * * *"},
		{"at minutes 1, 3, 5, … 15 past the hour (every 2 minutes, starting over each hour)", "1-15/2 * * * *"},
		{"at 15 seconds within minutes 0, 4, 8, … 56 in every hour (every 4 minutes)", "15 */4 * * * *"},
		{
			"at seconds 0, 7, 14, … 56 within minutes 0, 7, 14, … 56 in every hour " +
				"(every 7 seconds, starting over each minute; every 7 minutes, starting over each hour)",
			"*/7 */7 * * * *",
		},
		{
			"at seconds 0, 7, 14, … 56 within minutes 0, 7, 14, … 56 in every hour " +
				"(every 7 minutes, starting over each hour; every 7 seconds, starting over each minute)",
			"*/7 */7 * * * *",
		},
		{"at minutes 0, 15, 30, and 45 past the hour (every 15 minutes)", "*/15 * * * *"},
		{"at minutes 0, 15 and 30 past the hour (every 15 minutes)", "0-30/15 * * * *"},
		{"at minutes 0 thru 5 past the hour (every minute)", "0-5 * * * *"},
		{"AT MINUTES 0, 7, 14, … 56 PAST THE HOUR (EVERY 7 MINUTES, STARTING OVER EACH HOUR)", "*/7 * * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at minutes 0, 7, 15, … 56 past the hour", human.ErrMisplacedWord, "0, 7, 15, … 56"},
		{"at minutes 0, 7, 14, … 55 past the hour", human.ErrMisplacedWord, "0, 7, 14, … 55"},
		{"at minutes 0, … 56 past the hour", human.ErrMisplacedWord, "0, … 56"},
		{"at minutes … 56 past the hour", human.ErrMisplacedWord, "… 56"},
		{"at minutes 0 thru 5, 7, … 56 past the hour", human.ErrMisplacedWord, "0 thru 5, 7, … 56"},
		{"at minutes 14, 7, 0, … 56 past the hour", human.ErrMisplacedWord, "14, 7, 0, … 56"},
		{"at minutes 0, 7, 14, … past the hour", human.ErrMissingWord, "…"},
		{
			"at minutes 0, 15, 30, and 45 past the hour (every 7 minutes, starting over each hour)",
			human.ErrNoteMismatch, "every 7 minutes, starting over each hour",
		},
		{
			"at seconds 0, 7, 14, … 56 within minutes 0 and 30 in every hour " +
				"(every 7 seconds, starting over each minute; every 7 minutes, starting over each hour)",
			human.ErrNoteMismatch, "every 7 minutes, starting over each hour",
		},
		{"at 5 seconds within minutes 0 and 30 in every hour (every 5 seconds)", human.ErrNoteMismatch, "every 5 seconds"},
		{"at minutes 0 and 30 past the hour (every 30 seconds)", human.ErrNoteMismatch, "every 30 seconds"},
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 hours)", human.ErrNoteMismatch, "every 7 hours"},
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 minutes, starting over each day)", human.ErrMisplacedWord, "day"},
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 days)", human.ErrMisplacedWord, "days"},
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 minutes", human.ErrMissingWord, "minutes"},
		{"at minutes 0, 7, 14, … 56 past the hour (every 7 minutes) (every 7 minutes)", human.ErrMisplacedWord, "("},
		{"at minutes 0, 7, 14, … 56 past the hour ()", human.ErrMisplacedWord, ")"},
		{"at 9 am (every 7 minutes)", human.ErrMisplacedWord, "("},
		{"every 7 minutes (every 7 minutes)", human.ErrMisplacedWord, "("},
	})
}

// TestTimeErrors verifies the errors in a time given in parts.
func TestTimeErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at minutes 60 past the hour", cron.ErrOutOfRange, "60"},
		{"at minutes 0 thru 60 past the hour", cron.ErrOutOfRange, "60"},
		{"at seconds 60 within a minute", cron.ErrOutOfRange, "60"},
		{"at 60 seconds within a minute", cron.ErrOutOfRange, "60"},
		{"at 5 seconds within minute 60", cron.ErrOutOfRange, "60"},
		{"at minutes past the hour", human.ErrMissingWord, "minutes"},
		{"at minutes", human.ErrMissingWord, "minutes"},
		{"at minutes 0 thru past the hour", human.ErrMissingWord, "thru"},
		{"at minutes five past the hour", human.ErrUnknownWord, "five"},
		{"at 9 am and at minutes 0 and 30 past the hour", human.ErrMisplacedWord, "at minutes 0 and 30 past the hour"},
		{"at minutes 0 and 30 past the hour at 9 am", human.ErrMisplacedWord, "at 9 am"},
		{"at 9 am, and at minutes 0 and 30 past the hour", human.ErrMisplacedWord, "at minutes 0 and 30 past the hour"},
		{"at 9 am and at 5 pm", human.ErrMisplacedWord, "at 5 pm"},
		{"at 9 am, and at 5 pm", human.ErrMisplacedWord, "at 5 pm"},
		{"weekly and at 9 am", human.ErrMisplacedWord, "and"},
		{"every 2 days and at 9 am", human.ErrMisplacedWord, "and"},
		{"on Monday and at 9 am", human.ErrMisplacedWord, "and"},
		{"in January and at 9 am", human.ErrMisplacedWord, "and"},
		{"at minutes 0 and 30 past the hour, at 5 seconds within a minute", human.ErrMisplacedWord, "at 5 seconds within a minute"},
		{"at 5 seconds", human.ErrMissingWord, "seconds"},
		{"at 5 seconds past the hour", human.ErrMisplacedWord, "past"},
		{"at 5 seconds within the hour", human.ErrMisplacedWord, "the"},
		{"at 5 seconds past the top of the day", human.ErrMisplacedWord, "day"},
		{"every second for the minute", human.ErrMisplacedWord, "the"},
		{"weekly at the top of the hour", human.ErrMisplacedWord, "at the top of the hour"},
		{"every 5 minutes at minutes 0 and 30 past the hour", human.ErrMisplacedWord, "at minutes 0 and 30 past the hour"},
	})
	checkErrors(t, cron.StandardParser(), []errorTest{
		{"at 5 seconds within a minute", cron.ErrOptionRequired, "at 5 seconds within a minute"},
	})
}
