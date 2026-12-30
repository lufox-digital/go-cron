// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// "a.m." and "p.m." are read as "am" and "pm", wherever those can be.
func TestDottedHalves(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"at 9 a.m.", "0 9 * * *"},
		{"daily at 9 A.M.", "0 9 * * *"},
		{"at 5:30 p.m. on Monday", "30 17 * * 1"},
		{"at 9a.m., 1p.m., and 5 pm", "0 9,13,17 * * *"},
		{"every hour from 9 a.m. thru 5 p.m.", "0 9-17 * * *"},
		{"every minute during the 9 a.m. hour", "* 9 * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at 13 p.m.", human.ErrTimeInvalid, "13 p.m."},
		{"at 5:00 and 6:00 p.m.", human.ErrTimeInvalid, "5:00"},
		{"at a.m.", human.ErrMisplacedWord, "a.m."},
	})
}

// A time needs no "at" when it is "noon" or "midnight", or when "am", "pm" or a
// colon shows that it is one.
func TestTimeWithoutAt(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"9 am daily", "0 9 * * *"},
		{"daily 9 am", "0 9 * * *"},
		{"9 am", "0 9 * * *"},
		{"17:30 daily", "30 17 * * *"},
		{"daily, 9:00", "0 9 * * *"},
		{"weekdays 9 a.m.", "0 9 * * 1-5"},
		{"weekdays 17:30", "30 17 * * 1-5"},
		{"9 am and 5 pm on Monday", "0 9,17 * * 1"},
		{"on the 1st and 15th 9 am", "0 9 1,15 * *"},
		{"on the 1st, 9 am", "0 9 1 * *"},
		{"in June, 9 am", "0 9 * 6 *"},
		{"in year 2027, 9 am", "0 9 * * * 2027"},
		{"in years 2027 and 2029, 9 am", "0 9 * * * 2027,2029"},
		{"in years 2027 thru 2030, 9:30", "30 9 * * * 2027-2030"},
		{"noon daily", "0 12 * * *"},
		{"daily midnight", "0 0 * * *"},
		{"noon and 5 pm on Monday", "0 12,17 * * 1"},
		{"in years 2027 and 2029, noon", "0 12 * * * 2027,2029"},
		{"noon, 3 days before the last day of the month", "0 12 L-3 * *"},
		{"9 am London time", "CRON_TZ=Europe/London 0 9 * * *"},
		{"9 am, 3 days before the last day of the month", "0 9 L-3 * *"},
		{"12:30 am and at 30 minutes past every hour from 6 pm thru 11 pm", "30 0,18-23 * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"daily 9", human.ErrMisplacedWord, "9"},
		{"9 daily", human.ErrMisplacedWord, "9"},
		{"daily 25:00", human.ErrTimeInvalid, "25:00"},
		{"9:00 and 5 pm", human.ErrTimeInvalid, "9:00"},
		{"at 9 am daily 5 pm", human.ErrMisplacedWord, "5 pm"},
		{"9 am on Monday and 5 pm", human.ErrMisplacedWord, "5 pm"},
		{"at 9 am on Monday and 17:30", human.ErrMisplacedWord, "17:30"},
		{"at 9 am on Monday and noon", human.ErrMisplacedWord, "noon"},
		{"noon thru 5 pm", human.ErrMisplacedWord, "thru"},
		{"9 am and 5:30 pm", human.ErrNoCronForm, "9 am and 5:30 pm"},
		{"every 5 minutes 9 am", human.ErrMisplacedWord, "9 am"},
		{"every second 9 am", human.ErrMisplacedWord, "9 am"},
		{"every second noon", human.ErrMisplacedWord, "noon"},
		{"every hour from 9 am thru 5 pm and 11 pm", human.ErrMissingWord, "11 pm"},
	})
}

// Counts of a day of the week are words or numbers, one or a list in front of
// the day.
func TestCountedDays(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"3rd Friday", "0 0 * * 5#3"},
		{"at 9 am on the 3rd Friday of the month", "0 9 * * 5#3"},
		{"the first and third Friday", "0 0 * * 5#1,5#3"},
		{"on the first and the third Friday", "0 0 * * 5#1,5#3"},
		{"on the 1st and 3rd Friday", "0 0 * * 5#1,5#3"},
		{"on the 1st, 3rd Friday", "0 0 * * 5#1,5#3"},
		{"on the 1st, 2nd, and last Fridays", "0 0 * * 5#1,5#2,5#L"},
		{"on the first, third and last Friday", "0 0 * * 5#1,5#3,5#L"},
		{"the first and the 3rd Friday", "0 0 * * 5#1,5#3"},
		{"on Monday and the first and third Friday", "0 0 * * 1,5#1,5#3"},
		{"on the first and third Friday and the last Monday", "0 0 * * 5#1,5#3,1#L"},
		{"every Monday and the 1st and 3rd Friday", "0 0 * * 1,5#1,5#3"},
		{"monthly on the first and third Friday", "0 0 * * 5#1,5#3"},
		// These stay days of the month.
		{"on the 1st and 3rd", "0 0 1,3 * *"},
		{"on the 1st and 3rd in June", "0 0 1,3 6 *"},
		{"on the 13th when it falls on Friday", "0 0 13 * 5"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"on the 1st and the 3rd Friday", human.ErrMisplacedWord, "Friday"}, // the 1st of the month?
		{"on the 1st and the third Friday", human.ErrMisplacedWord, "and"},
		{"on the 1st, 2nd and the 3rd Friday", human.ErrMisplacedWord, "Friday"},
		{"on the 6th Friday", human.ErrMisplacedWord, "Friday"},
		{"on the 1st and 15th Friday", human.ErrMisplacedWord, "Friday"},
		{"every 2nd Friday", human.ErrMisplacedWord, "2nd"}, // every other week?
		{"every first and third Friday", human.ErrMisplacedWord, "first"},
		{"on the 1st and 3rd Friday and Monday", human.ErrMisplacedWord, "and"},
		{"the first and the 3rd", human.ErrMisplacedWord, "first"},
		{"the first third Friday", human.ErrMisplacedWord, "first"},
		// A count twice: the 1st of the month and the first Friday?
		{"on the 1st and first Friday", human.ErrMisplacedWord, "and"},
		{"on the 1st, first Friday", human.ErrMisplacedWord, "first Friday"},
		{"on the 1st, 2nd, and first Friday", human.ErrMisplacedWord, "and"},
		{"on the 2nd and 2nd Tuesday", human.ErrMisplacedWord, "Tuesday"},
		{"on the last and last Friday", human.ErrMisplacedWord, "last"},
	})
	checkErrors(t, cron.StandardParser(), []errorTest{
		{"on the first and 3rd Friday", cron.ErrOptionRequired, "first and 3rd Friday"},
	})
}

// An interval as long as a unit can start over in that unit.
func TestStartingOverInItsOwnUnit(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"every 60 minutes, starting over each hour", "0 * * * *"},
		{"every 60m, starting over each hour", "0 * * * *"},
		{"starting over each hour, every 60 minutes", "0 * * * *"},
		{"every 60 seconds, starting over each minute", "* * * * *"},
		{"every 24 hours, starting over each day", "0 0 * * *"},
		{"every 24 hours at 9 am, starting over each day", "0 9 * * *"},
		{"every hour, starting over each day", "0 * * * *"},
		{"every week, starting over each week", "0 0 * * 0"},
		{"every month, starting over each month", "0 0 1 * *"},
		{"every hour, starting over each hour", "0 * * * *"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 120 minutes, starting over each hour", human.ErrMisplacedWord, "hour"},
		{"every 60 minutes, starting over each minute", human.ErrMisplacedWord, "minute"},
		{"every 7 days, starting over each week", human.ErrMisplacedWord, "week"},
		{"every day, starting over each day", human.ErrMisplacedWord, "starting"}, // a choice of days
	})
}
