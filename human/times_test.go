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
		{"at minutes 50 thru 10 past the hour every day UTC", "CRON_TZ=UTC 0-10,50-59 * * * *"},
		{"at minutes 50 thru 10 in every hour from midnight thru 11 pm", "0-10,50-59 0-23 * * *"},
		{"at seconds 50 thru 10 within a minute", "0-10,50-59 * * * * *"},
		{"at seconds 50 thru 10 within minutes 0 thru 59 in every hour", "0-10,50-59 0-59 * * * *"},
		{"at minutes 0 thru 10 and 50 thru 59 during the 9 am hour", "0-10,50-59 9 * * *"},
		{"at seconds 0 thru 10 and 50 thru 59 within minute 30 on Monday", "0-10,50-59 30 * * * 1"},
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

// TestTimeHours verifies hours by name after a time in parts.
func TestTimeHours(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		// hourjoin
		{"every minute during the 9 am hour", "* 9 * * *"},
		{"every minute during the 1 am hour", "* 1 * * *"},
		{"every minute during the hours of midnight, 1 am, 2 am, 3 am, 4 am, and 5 am", "* 0-5 * * *"},
		{"every minute during the hours of midnight, 6 am, noon, and 6 pm in every day", "* */6 * * *"},
		{"at minutes 0 and 30 during the 9 am hour and the 5 pm hour", "0,30 9,17 * * *"},
		{"at minutes 0 and 30 during the hours of midnight, 6 am, noon, and 6 pm in every day", "0,30 */6 * * *"},
		{"at minutes 0, 5, 10, … 55 during the 9 am hour (every 5 minutes)", "*/5 9 * * *"},
		{
			"at minutes 0, 7, 14, … 56 during the hours of midnight, 1 am, 2 am, 10 pm, and 11 pm " +
				"(every 7 minutes, starting over each hour)",
			"*/7 0-2,22,23 * * *",
		},
		{"every second during the 9 am hour", "* * 9 * * *"},
		{"every second during the hours of midnight, 6 am, noon, and 6 pm in every day", "* * */6 * * *"},
		{"every second for minute 30 during the 9 am hour", "* 30 9 * * *"},
		{"at 5 seconds within every minute during the 9 am hour", "5 * 9 * * *"},
		{"at 5 seconds within minutes 0 and 30 during the 9 am hour and the 5 pm hour", "5 0,30 9,17 * * *"},
		{"at seconds 0 and 30 within minute 30 during the 9 am hour", "0,30 30 9 * * *"},
		// tophours
		{"at the top of the hours of midnight, 6 am, noon, and 6 pm in every day", "0 */6 * * *"},
		{"at 30 minutes past the hours of midnight, 6 am, noon, and 6 pm in every day", "30 */6 * * *"},
		{"at 5 seconds past the top of the hours of midnight, 6 am, noon, and 6 pm in every day", "5 0 */6 * * *"},
		{"at seconds 0 and 30 past the top of the 9 am hour", "0,30 0 9 * * *"},
		{"at the top of the 9 am hour and the 5 pm hour", "0 9,17 * * *"},
		{"at 30 minutes past the 9 am hour", "30 9 * * *"},
		// hand-written variants
		{"every minute during the hours of midnight, 6 am and noon", "* 0-12/6 * * *"},
		{"every minute during the hours of midnight, 6 am, and noon, on Monday", "* 0-12/6 * * 1"},
		{"every minute during the 9 am hour in every day in June", "* 9 * 6 *"},
		{"every minute during the 9am hour", "* 9 * * *"},
		{"every minute during the 12 am hour and the 12 pm hour", "* 0,12 * * *"},
		{"every minute during the 5 pm hour and the 9 am hour", "* 9,17 * * *"},
		{"EVERY MINUTE DURING THE 9 AM HOUR", "* 9 * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every minute during the 9:30 am hour", human.ErrTimeInvalid, "9:30 am"},
		{"every minute during the 13 pm hour", human.ErrTimeInvalid, "13 pm"},
		{"every minute during the 9 hour", human.ErrTimeInvalid, "9"},
		{"every minute during the 17:00 hour", human.ErrTimeInvalid, "17:00"},
		{"every minute during the 9:00 hour", human.ErrTimeInvalid, "9:00"},
		{"every minute during the hours of midnight, 6:00, noon, and 18:00", human.ErrTimeInvalid, "6:00"},
		{"at the top of every hour from 9 am thru 1 pm and the 17:00 hour", human.ErrTimeInvalid, "17:00"},
		{"every minute during the 9 am", human.ErrMissingWord, "am"},
		{"every minute during the hours of 9 am and 5 pm", human.ErrMisplacedWord, "9 am and 5 pm"},
		{"every minute during the hours of 9 am", human.ErrMisplacedWord, "9 am"},
		{"every minute during the 9 am hour and the 10 am hour and the 11 am hour", human.ErrMisplacedWord, "and"},
		{"every minute during 9 am", human.ErrMisplacedWord, "9"},
		{"every minute during the day", human.ErrMisplacedWord, "day"},
		{"every minute during", human.ErrMissingWord, "during"},
		{"at the top of the day", human.ErrMisplacedWord, "day"},
		{"every minute during the hours of midnight, 6 am, noon, and", human.ErrMissingWord, "and"},
		{"every minute during the hours of midnight, 6 am, and noon, banana", human.ErrUnknownWord, "banana"},
		{"every minute during the 9 am hour in every day on Monday", human.ErrMisplacedWord, "on Monday"},
		{"on Monday every minute during the 9 am hour in every day", human.ErrMisplacedWord, "in every day"},
	})
}

// TestTimeRanges verifies hour ranges after a time in parts, the span form,
// and a part of one run beside a range.
func TestTimeRanges(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		// hourrange after every hour and in every hour
		{"at the top of every hour from 5 am thru 11 pm every day", "0 5-23 * * *"},
		{"at the top of every hour from 9 am thru 5 pm every day", "0 9-17 * * *"},
		{"at 30 minutes past every hour from 9 am thru 5 pm every day", "30 9-17 * * *"},
		{"at 30 minutes past every hour from midnight thru 11 am every day", "30 0-11 * * *"},
		{"at 30 minutes past every hour from midnight thru 5 am and 8 pm thru 11 pm every day", "30 0-5,20-23 * * *"},
		{"at 5 seconds past the top of every hour from 9 am thru 5 pm every day", "5 0 9-17 * * *"},
		{"at 5 seconds within minute 30 in every hour from 9 am thru 5 pm every day", "5 30 9-17 * * *"},
		{"every second for minute 30 in every hour from 9 am thru 5 pm every day", "* 30 9-17 * * *"},
		{"every second for minute 0 in every hour from midnight thru 9 am and 5 pm thru 11 pm every day", "* 0 0-9,17-23 * * *"},
		// R12: every minute or every second, from the first run to the last
		{"every minute from 9 am thru 5:59 pm every day", "* 9-17 * * *"},
		{"every minute from midnight thru 11:59 am every day", "* 0-11 * * *"},
		{"every minute from midnight thru 5:59 am and 8 pm thru 11:59 pm every day", "* 0-5,20-23 * * *"},
		{"every second from 9 am thru 5:59:59 pm every day", "* * 9-17 * * *"},
		{"at 5 seconds within every minute from 9 am thru 5:59 pm every day", "5 * 9-17 * * *"},
		{"at 5 seconds within every minute from 9:00:05 am thru 5:59:05 pm every day", "5 * 9-17 * * *"},
		{"at 5 seconds within every minute from 9:00:05 am thru 5:59 pm every day", "5 * 9-17 * * *"},
		{"at seconds 0 and 30 within every minute from 9:00:00 am thru 5:59:30 pm", "0,30 * 9-17 * * *"},
		// span
		{"from 9 am thru 5:30 pm every day, at minutes 0 and 30 past each hour", "0,30 9-17 * * *"},
		{"from midnight thru 5:30 am every day, at minutes 0 and 30 past each hour", "0,30 0-5 * * *"},
		{
			"from 9 am thru 5:56 pm every day, at minutes 0, 7, 14, … 56 past each hour (every 7 minutes, starting over each hour)",
			"*/7 9-17 * * *",
		},
		{
			"from midnight thru 5:56 am and 8 pm thru 11:56 pm every day, at minutes 0, 7, 14, … 56 past each hour " +
				"(every 7 minutes, starting over each hour)",
			"*/7 0-5,20-23 * * *",
		},
		{"from 9 am thru 5:30:30 pm every day, at seconds 0 and 30 within minutes 0 and 30 past each hour", "0,30 0,30 9-17 * * *"},
		{"from 9 am thru 5:30:59 pm every day, every second for minutes 0 and 30 past each hour", "* 0,30 9-17 * * *"},
		// T9: a last part of one run, or of one hour
		{"at 30 minutes past every hour from midnight thru 5 am and at 11:30 pm every day", "30 0-5,23 * * *"},
		{"at 5 seconds past the top of every hour from midnight thru 5 am and at 11:00:05 pm every day", "5 0 0-5,23 * * *"},
		{"at 5 seconds within minute 30 in every hour from midnight thru 5 am and at 11:30:05 pm every day", "5 30 0-5,23 * * *"},
		{"at seconds 0 and 30 past the top of every hour from midnight thru 5 am and the 11 pm hour every day", "0,30 0 0-5,23 * * *"},
		{"at seconds 0 and 30 within minute 5 in every hour from midnight thru 5 am and during the 11 pm hour every day", "0,30 5 0-5,23 * * *"},
		{"every second for minute 0 in every hour from midnight thru 5 am and during the 11 pm hour every day", "* 0 0-5,23 * * *"},
		// T9: a first part of one run, or of one hour
		{"at 12:30 am and at 30 minutes past every hour from 6 pm thru 11 pm every day", "30 0,18-23 * * *"},
		{"at 12:00:05 am and at 5 seconds past the top of every hour from 6 pm thru 11 pm every day", "5 0 0,18-23 * * *"},
		{"at 12:30:05 am and at 5 seconds within minute 30 in every hour from 6 pm thru 11 pm every day", "5 30 0,18-23 * * *"},
		{"at seconds 0 and 30 past the top of the midnight hour and every hour from 6 pm thru 11 pm every day", "0,30 0 0,18-23 * * *"},
		{"at seconds 0 and 30 within minute 5 during the midnight hour and in every hour from 6 pm thru 11 pm every day", "0,30 5 0,18-23 * * *"},
		{"every second for minute 59 during the midnight hour and in every hour from 6 am thru 11 pm every day", "* 59 0,6-23 * * *"},
		// a day in place of every day, and a note after it or after a zone
		{"at the top of every hour from 9 am thru 5 pm on Monday thru Friday", "0 9-17 * * 1-5"},
		{"every minute from 9 am thru 5:59 pm on Monday thru Friday", "* 9-17 * * 1-5"},
		{"from 12 am thru 5:30 am and 8 pm thru 11:30 pm, at minutes 0 and 30 past each hour on Monday", "0,30 0-5,20-23 * * 1"},
		{
			"from 9 am thru 5:56 pm, at minutes 0, 7, 14, … 56 past each hour on Monday thru Friday " +
				"(every 7 minutes, starting over each hour)",
			"*/7 9-17 * * 1-5",
		},
		{"at minutes 0, 15, 30, and 45 past the hour on Monday (every 15 minutes)", "*/15 * * * 1"},
		{"at minutes 0, 15, 30, and 45 past the hour UTC (every 15 minutes)", "CRON_TZ=UTC */15 * * * *"},
		{"at minutes 0, 7, 14, … 56 past the hour on Monday New York time (every 7 minutes)", "CRON_TZ=America/New_York */7 * * * 1"},
		// one hour, and a wrapped range written as one
		{"at the top of every hour from 9 am thru 9 am every day", "0 9 * * *"},
		{"every minute from 9 am thru 9:59 am every day", "* 9 * * *"},
		{"at the top of every hour from 5 pm thru 9 am every day", "0 0-9,17-23 * * *"},
		{"every minute from 5 pm thru 9:59 am every day", "* 0-9,17-23 * * *"},
		{"from 5 pm thru 9:30 am every day, at minutes 0 and 30 past each hour", "0,30 0-9,17-23 * * *"},
		{"every minute from 5 pm thru 9:59 am UTC", "CRON_TZ=UTC * 0-9,17-23 * * *"},
		{"every minute from midnight thru 9:59 am and 5 pm thru 11:59 pm on Monday", "* 0-9,17-23 * * 1"},
		// 24-hour clocks
		{"every minute from 9:00 thru 17:59 every day", "* 9-17 * * *"},
		{"every minute from 0:00 thru 5:59 and 20:00 thru 23:59", "* 0-5,20-23 * * *"},
		{"at the top of every hour from 13:00 thru 17:00", "0 13-17 * * *"},
		{"at 30 minutes past every hour from 0:00 thru 5:00", "30 0-5 * * *"},
		{"at the top of every hour from 9 am thru 1 pm and at 17:00", "0 9-13,17 * * *"},
		{"at 13:00 and at the top of every hour from 14:00 thru 17:00", "0 13-17 * * *"},
		{"from 9:00 thru 17:30, at minutes 0 and 30 past each hour", "0,30 9-17 * * *"},
		{"every minute from 9:00 thru 11:59", "* 9-11 * * *"},
		// past midnight, from a start that only a 24-hour clock has or that
		// names its half of the day
		{"every minute from 22:00 thru 5:59", "* 0-5,22,23 * * *"},
		{"every minute from 13:00 thru 12:59", "* 0-23 * * *"},
		{"at the top of every hour from 22:00 thru 5:00", "0 0-5,22,23 * * *"},
		{"from 22:00 thru 5:30, at minutes 0 and 30 past each hour", "0,30 0-5,22,23 * * *"},
		{"at the top of every hour from 9pm thru 5am", "0 0-5,21-23 * * *"},
		{"every minute from noon thru 5:59 am", "* 0-5,12-23 * * *"},
		{"every minute from noon thru 0:59", "* 0,12-23 * * *"},
		{"every minute from 9:00 thru 0:59", "* 0,9-23 * * *"},
		{"every minute from 12:00 thru 0:59", "* 0,12-23 * * *"},
		{"at the top of every hour from 9:00 thru 0:00", "0 0,9-23 * * *"},
		{"every minute from noon thru 5:59 pm", "* 12-17 * * *"},
		{"every minute from noon thru 17:59", "* 12-17 * * *"},
		// a list of ranges in order, or with a time only a 24-hour clock has
		{"every minute from 1:00 thru 5:59 and 9:00 thru 11:59", "* 1-5,9-11 * * *"},
		{"every minute from 9:00 thru 11:59 and 13:00 thru 17:59", "* 9-11,13-17 * * *"},
		{"every minute from 9:00 thru 17:59 and 1:00 thru 5:59", "* 1-5,9-17 * * *"},
		{"every minute from 9:00 thru 11:59 and 1:00 thru 17:59", "* 1-17 * * *"},
		// hand-written variants
		{"at the top of every hour from 9 am thru 5 pm", "0 9-17 * * *"},
		{"at the top of every hour from 9 am through 5 pm every day", "0 9-17 * * *"},
		{"at the top of every hour from 9 am to 5 pm every day", "0 9-17 * * *"},
		{"every minute from 9am thru 5:59pm every day", "* 9-17 * * *"},
		{"at 30 minutes past every hour from 9 am thru 5 pm and at 9:30 pm", "30 9-17,21 * * *"},
		{"AT THE TOP OF EVERY HOUR FROM 9 AM THRU 5 PM EVERY DAY", "0 9-17 * * *"},
		{"From 9 AM Thru 5:30 PM Every Day, At Minutes 0 And 30 Past Each Hour", "0,30 9-17 * * *"},
	})
	checkSpecs(t, cron.StandardParser(), []specTest{
		{"every minute from 9 am thru 5:59 pm every day", "* 9-17 * * *"},
	})
	checkErrors(t, cron.StandardParser(), []errorTest{
		{"every second from 9 am thru 5:59:59 pm", cron.ErrOptionRequired, "every second from 9 am thru 5:59:59 pm"},
	})
}

// TestTimeRangeErrors verifies the errors in hour ranges, in the span form
// and in a part of one run.
func TestTimeRangeErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		// an end that is not a run of the schedule
		{"every minute from 9 am thru 5:30 pm every day", human.ErrNoCronForm, "9 am thru 5:30 pm"},
		{"every second from 9 am thru 5:59 pm every day", human.ErrNoCronForm, "9 am thru 5:59 pm"},
		{"every minute from 9:30 am thru 5:59 pm", human.ErrNoCronForm, "9:30 am thru 5:59 pm"},
		{"at the top of every hour from 9 am thru 5:30 pm", human.ErrNoCronForm, "9 am thru 5:30 pm"},
		{"at 30 minutes past every hour from 9:30 am thru 5:30 pm every day", human.ErrNoCronForm, "9:30 am thru 5:30 pm"},
		{"from 9 am thru 5:30 pm every day, at minutes 0, 15, 30, and 45 past each hour", human.ErrNoCronForm, "9 am thru 5:30 pm"},
		{"from 9:15 am thru 5:30 pm every day, at minutes 0 and 30 past each hour", human.ErrNoCronForm, "9:15 am thru 5:30 pm"},
		{"from midnight thru 5:30 am and 8 pm thru 11 pm every day, at minutes 0 and 30 past each hour", human.ErrNoCronForm, "8 pm thru 11 pm"},
		// a range past midnight beside a choice of days or months
		{"every minute from 5 pm thru 9:59 am on Monday", human.ErrNoCronForm, "5 pm thru 9:59 am"},
		{"every minute from 5 pm thru 9:59 am in January", human.ErrNoCronForm, "5 pm thru 9:59 am"},
		{"every minute from 5 pm thru 9:59 am on Monday UTC", human.ErrNoCronForm, "5 pm thru 9:59 am"},
		{"at the top of every hour from 10 pm thru 2 am on Monday", human.ErrNoCronForm, "10 pm thru 2 am"},
		{"at the top of every hour from 10 pm thru 2 am on the 1st of the month", human.ErrNoCronForm, "10 pm thru 2 am"},
		{"at 30 minutes past every hour from 9 am thru 5 pm and 10 pm thru 2 am on weekdays", human.ErrNoCronForm, "10 pm thru 2 am"},
		{"at 5 seconds within minute 30 in every hour from 10 pm thru 2 am in January", human.ErrNoCronForm, "10 pm thru 2 am"},
		{"at the top of the noon hour and every hour from 10 pm thru 2 am on Monday", human.ErrNoCronForm, "10 pm thru 2 am"},
		{"from 5 pm thru 9:30 am, at minutes 0 and 30 past each hour on Monday", human.ErrNoCronForm, "5 pm thru 9:30 am"},
		{"from 5 pm thru 9:30 am, at minutes 0 and 30 past each hour on the 1st of the month", human.ErrNoCronForm, "5 pm thru 9:30 am"},
		// a range past the end of the hour beside hours, days or months
		{"at minutes 50 thru 10 during the 9 am hour", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 50 thru 10 in every hour from 9 am thru 5 pm", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 50 thru 10 in every hour from 1 am thru 11 pm", human.ErrNoCronForm, "50 thru 10"}, // every hour but one
		{"at minutes 50 thru 10 every 2 hours starting with the midnight hour", human.ErrNoCronForm, "50 thru 10"},
		{"from 9 am thru 5:59 pm, at minutes 50 thru 10 past each hour", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 50 thru 10 past the hour on Monday", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 50 thru 10 past the hour on the 1st of the month", human.ErrNoCronForm, "50 thru 10"},
		{"in January at minutes 50 thru 10 past the hour", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 50 thru 10 past the hour in year 2027", human.ErrNoCronForm, "50 thru 10"},
		{"at minutes 20, 55 thru 5 and 50 thru 10 during the 9 am hour", human.ErrNoCronForm, "55 thru 5"},
		// a range past the end of the minute beside minutes, hours, days or months
		{"at seconds 50 thru 10 within minute 30", human.ErrNoCronForm, "50 thru 10"},
		{"at seconds 50 thru 10 past the top of every hour", human.ErrNoCronForm, "50 thru 10"},
		{"at seconds 50 thru 10 within every minute from 9 am thru 5:59 pm", human.ErrNoCronForm, "50 thru 10"},
		{"at seconds 50 thru 10 within every minute on Monday", human.ErrNoCronForm, "50 thru 10"},
		{"at seconds 50 thru 10 within every minute in January", human.ErrNoCronForm, "50 thru 10"},
		{"every second for minutes 50 thru 10 during the 9 am hour", human.ErrNoCronForm, "50 thru 10"},
		// a part of one run whose minute or second differs
		{"at 12:15 am and at 30 minutes past every hour from 6 pm thru 11 pm every day", human.ErrNoCronForm, "at 12:15 am"},
		{"at 12:00:30 am and at 5 seconds past the top of every hour from 6 pm thru 11 pm", human.ErrNoCronForm, "at 12:00:30 am"},
		{"at 12:30 am and at minutes 0 and 30 in every hour from 6 pm thru 11 pm", human.ErrNoCronForm, "at 12:30 am"},
		{"at 30 minutes past every hour from midnight thru 5 am and at 11:15 pm every day", human.ErrNoCronForm, "at 11:15 pm"},
		{"at the top of every hour from 9 am thru 5 pm and at 6:30 pm", human.ErrNoCronForm, "at 6:30 pm"},
		// a part of one run with no range
		{"at 12:30 am and at 30 minutes past the hour", human.ErrMisplacedWord, "at 30 minutes past the hour"},
		{"at 12:30 am and at 30 minutes past every hour", human.ErrMisplacedWord, "at 30 minutes past every hour"},
		{
			"at 12:30 am and at 5 seconds within every minute from 6 pm thru 11:59 pm",
			human.ErrMisplacedWord, "at 5 seconds within every minute from 6 pm thru 11:59 pm",
		},
		// the list of hours stops before "and"
		{"at the top of the hours of midnight, 1 am, and 2 am and every hour from 6 pm thru 11 pm", human.ErrMisplacedWord, "and"},
		{"at 5 seconds within every minute from 9:00:05 am thru 5:59:00 pm", human.ErrNoCronForm, "9:00:05 am thru 5:59:00 pm"},
		{"at 5 seconds within every minute from 9:00:00 am thru 5:59 pm", human.ErrNoCronForm, "9:00:00 am thru 5:59 pm"},
		{"every minute during the hours of midnight, 1 am, and 2 am and in every hour from 6 pm thru 11 pm", human.ErrMisplacedWord, "and"},
		{"at 30 minutes past every hour from 9 am thru 5 pm and during the 9 pm hour", human.ErrMisplacedWord, "and"},
		{"at the top of every hour from 9 am thru 5 pm and the 9 pm", human.ErrMissingWord, "pm"},
		{"at the top of the midnight hour and every hour every day", human.ErrMisplacedWord, "every"},
		{"at the top of the midnight hour and every hour", human.ErrMissingWord, "hour"},
		// the words of a range
		{"every minute from 9 thru 5:59 pm", human.ErrTimeInvalid, "9"},
		{"every minute from 9:00 thru 5:59 pm", human.ErrTimeInvalid, "9:00"},
		{"every minute from 9 am thru 5:59", human.ErrTimeInvalid, "5:59"},
		{"every minute from 25:00 thru 5:59 pm", human.ErrTimeInvalid, "25:00"},
		{"every minute from 17 thru 18:59", human.ErrTimeInvalid, "17"},
		// past midnight, from a start that could be in the morning or evening
		{"every minute from 9:00 thru 5:59", human.ErrTimeInvalid, "9:00"},
		{"every minute from 12:00 thru 5:59", human.ErrTimeInvalid, "12:00"},
		{"every minute from 20:00 thru 23:59 and 9:00 thru 1:59", human.ErrTimeInvalid, "9:00"},
		{"at the top of every hour from 9:00 thru 5:00", human.ErrTimeInvalid, "9:00"},
		{"at the top of every hour from 9:00 thru midnight", human.ErrTimeInvalid, "9:00"},
		{"from 9:00 thru 5:30, at minutes 0 and 30 past each hour", human.ErrTimeInvalid, "9:00"},
		// past midnight from noon, to an end that could be one of two
		{"every minute from noon thru 5:59", human.ErrTimeInvalid, "5:59"},
		{"at the top of every hour from noon thru 5:00", human.ErrTimeInvalid, "5:00"},
		// a start before the one in front of it, which could be in the evening
		{"every minute from 9:00 thru 11:59 and 1:00 thru 5:59", human.ErrTimeInvalid, "1:00"},
		{"every minute from noon thru 12:59 and 1:00 thru 5:59", human.ErrTimeInvalid, "1:00"},
		{"at the top of every hour from 9:00 thru 11:00 and 1:00 thru 5:00", human.ErrTimeInvalid, "1:00"},
		{"at the top of every hour from 1 pm thru 5 pm and at 9:00", human.ErrTimeInvalid, "9:00"},
		{"at 9:00 and at the top of every hour from 1 pm thru 5 pm", human.ErrTimeInvalid, "9:00"},
		{"every minute from 9 am to", human.ErrMissingWord, "to"},
		{"every minute from 9 am every day", human.ErrMisplacedWord, "every"},
		{"at the top of every hour from 13 pm thru 5 pm", human.ErrTimeInvalid, "13 pm"},
		// a range after a repeat or a time
		{"every 15 minutes from 9 am to 5 pm on weekdays", human.ErrMisplacedWord, "from 9 am to 5 pm"},
		{"every 30 minutes from 9 am thru 5 pm", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"every 5 minutes from 9 am thru 5 pm every day", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"hourly from 9 am thru 5 pm", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"every second for minute 30 from 9 am thru 5 pm", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"at 9 am from 9 am thru 5 pm", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"at minutes 0 and 30 past the hour from 9 am thru 5 pm", human.ErrMisplacedWord, "from 9 am thru 5 pm"},
		{"every 15 minutes from 9 am", human.ErrMissingWord, "9 am"},
		// the words of the span form
		{"from 9 am thru 5 pm every day", human.ErrMissingWord, "day"},
		{"from 9 am thru 5:30 pm every day at minutes 0 and 30 past each hour", human.ErrMisplacedWord, "at"},
		{"from 9 am thru 5:30 pm every day, at minutes 0 and 30 past the hour", human.ErrMisplacedWord, "the"},
		{"from 9 am thru 5:30 pm every day, at 9 am", human.ErrMisplacedWord, "at"},
		{"from 9 am thru 5:30 pm every day, at 30 minutes past each hour", human.ErrMisplacedWord, "each"},
		{"from 9 am thru 5:30 pm every day, at minutes 0 and 30 past each hour on Monday", human.ErrMisplacedWord, "on Monday"},
		{"from 9 am thru 5:30 pm every day, at minutes 0 and 30 past each hour (every 15 minutes)", human.ErrNoteMismatch, "every 15 minutes"},
		// a note after a day or a zone is still one note, after a time in parts
		{"at minutes 0, 15, 30, and 45 past the hour (every 15 minutes) on Monday (every 15 minutes)", human.ErrMisplacedWord, "("},
		{"at 9 am on Monday (every 7 minutes)", human.ErrMisplacedWord, "("},
		{"at minutes 0, 15, 30, and 45 past the hour UTC (every 7 minutes)", human.ErrNoteMismatch, "every 7 minutes"},
	})
}

// TestTimeHourSteps verifies hour steps: on their own, with the minute and
// second in their clock times, and after minutes or seconds, by hour.
func TestTimeHourSteps(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		// hourstep
		{"every 2 hours starting at 12:30 am in every day", "30 */2 * * *"},
		{"every 2 hours from 9:15 am thru 11:15 pm in every day", "15 9-23/2 * * *"},
		{"every 3 hours from 5 am thru 11 pm in every day", "0 5-23/3 * * *"},
		{"every 2 hours from midnight thru 10 am and 8 pm thru 10 pm in every day", "0 0,2,4,6,8,10,20,22 * * *"},
		{"every 2 hours starting at 12:30 am on Monday", "30 */2 * * 1"},
		// oneparts
		{"every 2 hours from midnight thru 10 am and at 10 pm in every day", "0 0,2,4,6,8,10,22 * * *"},
		{"every 2 hours at midnight and from 4 am thru 10 pm in every day", "0 0,4,6,8,10,12,14,16,18,20,22 * * *"},
		// hstep after minutes or seconds
		{"every minute every 2 hours starting with the midnight hour in every day", "* */2 * * *"},
		{"every minute every 3 hours from the 1 am hour thru the 10 pm hour in every day", "* 1-22/3 * * *"},
		{"at minutes 0, 15, 30, and 45 every 2 hours starting with the midnight hour in every day", "*/15 */2 * * *"},
		{"at minutes 0 and 30 every 3 hours from the 1 am hour thru the 10 pm hour in every day", "0,30 1-22/3 * * *"},
		{"at 5 seconds within minutes 0, 15, 30, and 45 every 2 hours starting with the midnight hour in every day", "5 */15 */2 * * *"},
		{"at seconds 0 and 30 past the top of every 2 hours starting with the midnight hour in every day", "0,30 0 */2 * * *"},
		{"at minutes 0, 15, 30, and 45 every 2 hours starting with the 12 am hour on Monday", "*/15 */2 * * 1"},
		{
			"every minute every 2 hours from the midnight hour thru the 10 am hour and the 8 pm hour thru the 10 pm hour in every day",
			"* 0,2,4,6,8,10,20,22 * * *",
		},
		// hone
		{
			"every minute every 2 hours from the midnight hour thru the 10 am hour and during the 10 pm hour in every day",
			"* 0,2,4,6,8,10,22 * * *",
		},
		{
			"every minute every 2 hours during the midnight hour and from the 4 am hour thru the 10 pm hour in every day",
			"* 0,4,6,8,10,12,14,16,18,20,22 * * *",
		},
		// a start whose runs stay apart over midnight, a range written as one,
		// and ranges that each start the step
		{"every 2 hours starting at 1:30 am", "30 1-23/2 * * *"},
		{"every 3 hours starting at midnight", "0 */3 * * *"},
		{"every 2 hours from 8 pm thru 10 am", "0 0,2,4,6,8,10,20,22 * * *"},
		{"every 3 hours from 9 pm thru 6 am every day", "0 0,3,6,21 * * *"},
		{"every minute every 2 hours from the 8 pm hour thru the 2 am hour", "* 0,2,20,22 * * *"},
		{"every 2 hours from 9 am thru 9 am", "0 9 * * *"},
		{"every 2 hours from 9:00 thru 17:00", "0 9-17/2 * * *"},
		{"every 2 hours from 20:00 thru 4:00", "0 0,2,4,20,22 * * *"},
		{"every 2 hours starting at 0:30", "30 */2 * * *"},
		{"every 2 hours from 0:00 thru 10:00 and at 22:00", "0 0,2,4,6,8,10,22 * * *"},
		{"every 2 hours at 0:00 and from 4:00 thru 22:00", "0 0,4,6,8,10,12,14,16,18,20,22 * * *"},
		{"every hour from 13:00 thru 17:00", "0 13-17 * * *"},
		{"every 2 hours from 1 am thru 5 am and 8 pm thru 10 pm", "0 1,3,5,20,22 * * *"},
		{"every 2 hours from midnight thru 4 am and 8 pm thru 10 pm and at 6 pm", "0 0,2,4,18,20,22 * * *"},
		{"every 2 hours at midnight and from 4 am thru 8 am and 6 pm thru 10 pm", "0 0,4,6,8,18,20,22 * * *"},
		{"every 1 hours from 9 am thru 5 pm", "0 9-17 * * *"},
		{"every hour from 9 am thru 5 pm", "0 9-17 * * *"},
		{"every hour from 9:15 am thru 5:15 pm", "15 9-17 * * *"},
		{"every hour from 9 am thru 5 pm and at 9 pm", "0 9-17,21 * * *"},
		{"every hour from midnight thru 5 am and 8 pm thru 11 pm", "0 0-5,20-23 * * *"},
		{"every hour from 9 am thru 9 am", "0 9 * * *"},
		{"every hour from 10 pm thru 2 am every day", "0 0-2,22,23 * * *"},
		{"every hour from 9 am thru 5 pm on Monday thru Friday", "0 9-17 * * 1-5"},
		{"every hour from 9 am thru 5 pm (every hour)", "0 9-17 * * *"},
		{"every 2 hours from 9:00:30 am thru 5:00:30 pm", "30 0 9-17/2 * * *"},
		{"at the top of every 2 hours starting with the midnight hour", "0 */2 * * *"},
		{"at 30 minutes past every 2 hours from the 9 am hour thru the 5 pm hour", "30 9-17/2 * * *"},
		{"every second every 2 hours starting with the midnight hour", "* * */2 * * *"},
		// a day in place of every day, and a note
		{"every 2 hours from 9 am thru 5 pm every day", "0 9-17/2 * * *"},
		{"every 2 hours from 9 am thru 5 pm on Monday thru Friday", "0 9-17/2 * * 1-5"},
		{"every 2 hours from 9 am thru 11 pm (every 2 hours)", "0 9-23/2 * * *"},
		{"at minutes 0 and 30 every 3 hours from the 1 am hour thru the 10 pm hour (every 30 minutes; every 3 hours)", "0,30 1-22/3 * * *"},
		// hand-written variants
		{"every 2 hours from 9:15 am through 11:15 pm", "15 9-23/2 * * *"},
		{"every 2 hours from 9 am to 9 pm", "0 9-21/2 * * *"},
		{"every 2 hours from 9am thru 9pm", "0 9-21/2 * * *"},
		{"every minute every 3 hours from the 1 am hour through the 10 pm hour", "* 1-22/3 * * *"},
		{"EVERY 2 HOURS STARTING AT 12:30 AM IN EVERY DAY", "30 */2 * * *"},
		{"Every Minute Every 2 Hours Starting With The Midnight Hour", "* */2 * * *"},
	})
}

// TestTimeHourStepErrors verifies the errors in hour steps, and that "every N
// hours" without the words of a step is still a repeat.
func TestTimeHourStepErrors(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"every 2 hours", "0 */2 * * *"},
		{"every 2 hours, starting over each day", "0 */2 * * *"},
		{"every hour", "0 * * * *"},
		{"every hour, starting over each day", "0 * * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 2 hours starting at midnight in every day on Monday", human.ErrMisplacedWord, "on Monday"},
		{"every minute every 2 hours starting with the midnight hour in every day on Monday", human.ErrMisplacedWord, "on Monday"},
		// a range end that is not a run of the step
		{"every 2 hours from 9 am thru 10 am", human.ErrNoCronForm, "9 am thru 10 am"},
		{"every 2 hours from midnight thru 10 am and 8 pm thru 11 pm", human.ErrNoCronForm, "8 pm thru 11 pm"},
		{"every minute every 3 hours from the 1 am hour thru the 9 pm hour", human.ErrNoCronForm, "the 1 am hour thru the 9 pm hour"},
		// a start whose runs are not the step apart over midnight
		{"every 2 hours starting at 4 am", human.ErrNoCronForm, "every 2 hours starting at 4 am"},
		{"every 5 hours starting at midnight", human.ErrNoCronForm, "every 5 hours starting at midnight"},
		{"every minute every 2 hours starting with the 4 am hour", human.ErrNoCronForm, "every 2 hours starting with the 4 am hour"},
		// the size of the step
		{"every 0 hours starting at 1 am", cron.ErrStepNotPositive, "0"},
		{"every 24 hours starting at midnight", cron.ErrOutOfRange, "24"},
		{"every minute every 0 hours starting with the midnight hour", cron.ErrStepNotPositive, "0"},
		// clock times whose minutes or seconds differ
		{"every 2 hours from 9:15 am thru 11:30 pm", human.ErrNoCronForm, "9:15 am thru 11:30 pm"},
		{"every 2 hours from 9 am thru 11 pm and 8:30 pm thru 10:30 pm", human.ErrNoCronForm, "8:30 pm thru 10:30 pm"},
		{"every 2 hours from midnight thru 10 am and at 10:30 pm", human.ErrNoCronForm, "at 10:30 pm"},
		{"every 2 hours at 12:30 am and from 4 am thru 10 pm", human.ErrNoCronForm, "at 12:30 am"},
		{"every 2 hours from 9 am thru 5 pm and at 6:00:30 pm", human.ErrNoCronForm, "at 6:00:30 pm"},
		{"every hour from 9 am thru 5:30 pm", human.ErrNoCronForm, "9 am thru 5:30 pm"},
		{"every hour from 9:15 am thru 5 pm", human.ErrNoCronForm, "9:15 am thru 5 pm"},
		{"every hour from 9 am thru 5 pm and at 6:30 pm", human.ErrNoCronForm, "at 6:30 pm"},
		{"every hour from 10 pm thru 2 am on Monday", human.ErrNoCronForm, "10 pm thru 2 am"},
		// the words of a step
		{"every 2 hours from 9 am", human.ErrMissingWord, "9 am"},
		{"every 2 hours from 9 am thru", human.ErrMissingWord, "thru"},
		{"every 2 hours from 9 am thru 5 pm and", human.ErrMissingWord, "and"},
		{"every 2 hours from 9 thru 5 pm", human.ErrTimeInvalid, "9"},
		{"every 2 hours from 9:00 thru 5 pm", human.ErrTimeInvalid, "9:00"},
		{"every 2 hours from 9:00 thru 5:00", human.ErrTimeInvalid, "9:00"},
		{"every hour from 9:00 thru 5:00", human.ErrTimeInvalid, "9:00"},
		{"every 2 hours from noon thru 4:00", human.ErrTimeInvalid, "4:00"},
		{"every 2 hours from 9:00 thru 11:00 and 1:00 thru 5:00", human.ErrTimeInvalid, "1:00"},
		{"every 2 hours starting at 9", human.ErrTimeInvalid, "9"},
		{"every 2 hours at 9:00 and from 1 pm thru 5 pm", human.ErrTimeInvalid, "9:00"},
		{"every 2 hours from 9 am thur 5 pm", human.ErrUnknownWord, "thur"},
		{"every 2 hours at midnight and from 4 am", human.ErrMissingWord, "4 am"},
		{"every 2 hours starting at", human.ErrMissingWord, "at"},
		{"every 2 hours at midnight", human.ErrMisplacedWord, "at midnight"},
		{"every 2 hours starting with the midnight hour", human.ErrMissingWord, "every 2 hours"},
		{"every 2 hours from the 1 am hour thru the 10 pm hour", human.ErrMissingWord, "every 2 hours"},
		{"every minute every 2 hours", human.ErrMissingWord, "hours"},
		{"every minute every 2 hours from the 9 am hour", human.ErrMissingWord, "the 9 am hour"},
		{"every minute every 2 hours from the 9:30 am hour thru the 5 pm hour", human.ErrTimeInvalid, "9:30 am"},
		{"every minute every 2 hours starting at 12:30 am", human.ErrMisplacedWord, "starting"},
		{"every minute every 2 hours from 9 am thru 5 pm", human.ErrMisplacedWord, "9"},
		{"every 2 hours from 9 am thru 11 pm (every 3 hours)", human.ErrNoteMismatch, "every 3 hours"},
		// a range past midnight beside a choice of days or months
		{"every 3 hours from 9 pm thru 6 am on Monday", human.ErrNoCronForm, "9 pm thru 6 am"},
		{"every 3 hours from 9 pm thru 6 am on the 1st of the month", human.ErrNoCronForm, "9 pm thru 6 am"},
		{"every 3 hours from 9 pm thru 6 am in January", human.ErrNoCronForm, "9 pm thru 6 am"},
		{"every 2 hours at noon and from 8 pm thru 2 am on Monday", human.ErrNoCronForm, "8 pm thru 2 am"},
		{
			"every minute every 2 hours from the 8 pm hour thru the 2 am hour on Monday",
			human.ErrNoCronForm, "the 8 pm hour thru the 2 am hour",
		},
		// a range of the span form with no end
		{"from 9 am", human.ErrMissingWord, "9 am"},
		{"from 9 am thru 5:30 pm and 8 pm", human.ErrMissingWord, "8 pm"},
		// a list of hours ends before "and", and a word that is not an hour is
		// an error
		{"every minute during the hours of 9 am, 10 am, foo", human.ErrUnknownWord, "foo"},
		{"every minute during the hours of 9 am, 10 am, every day", human.ErrMisplacedWord, "9 am, 10 am"},
	})
}
