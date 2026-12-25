// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"errors"
	"reflect"
	"testing"

	cron "github.com/netresearch/go-cron"
)

func FuzzParse(f *testing.F) {
	for _, text := range []string{
		"", " ", ",", "0 9 * * MON-FRI", "TZ=UTC 0 9 * * *", "@lang-en", "@lang-en ", "@lang-fr daily", "@lang-", "@lang-e1", "@lang-EN",
		" @lang-en daily", "CRON_TZ=UTC @lang-en daily", "@LANG-EN",
		"TZ=UTC daily", "TZ=", `TZ="" daily`,
		"daily at 9:30am", "at 9 am, 1 pm, and 5:30 pm", "weekdays at 6pm", "every monday at noon",
		"on the 1st, 15th, and last day of the month", "the third Friday in June", "on the weekday nearest the 15th",
		"every 5 minutes", "every 7 minutes, starting over each hour", "every 1h30m from Unix epoch",
		"every 2 days at 9 am", "every 18 months", "monthly on the 15th", "at 15 minutes past the hour",
		"at 9 am every day New York time, 5 hours behind UTC, 4 hours from March to November",
		"yearly, starting over each year", "every second on Friday", "every 250ms from Unix epoch", "at 5:00 and 6:00 pm",
		// descriptions of times
		"at 5 seconds within minute 30 in every hour", "every second for minutes 0 and 30 in every hour",
		"at seconds 0 and 30 past the top of every hour", "at minutes 0 thru 10 and 50 thru 59 past the hour",
		"at minutes 0, 7, 14, … 56 past the hour (every 7 minutes, starting over each hour)",
		"at 5 seconds within minutes 0 and 30 during the 9 am hour and the 5 pm hour",
		"at the top of the hours of midnight, 6 am, noon, and 6 pm in every day",
		"at 30 minutes past every hour from midnight thru 5 am and 8 pm thru 11 pm every day",
		"every minute from 9 am thru 5:59 pm every day", "at 5 seconds within every minute from 9 am thru 5:59 pm every day",
		"from 9 am thru 5:56 pm every day, at minutes 0, 7, 14, … 56 past each hour (every 7 minutes, starting over each hour)",
		"at 30 minutes past every hour from midnight thru 5 am and at 11:30 pm every day",
		"at 12:30 am and at 30 minutes past every hour from 6 pm thru 11 pm every day",
		"at seconds 0 and 30 past the top of the midnight hour and every hour from 6 pm thru 11 pm every day",
		"every second for minute 0 in every hour from midnight thru 5 am and during the 11 pm hour every day",
		"every 2 hours starting at 12:30 am in every day", "every 2 hours from midnight thru 10 am and 8 pm thru 10 pm in every day",
		"every 2 hours at midnight and from 4 am thru 10 pm in every day",
		"at minutes 0, 15, 30, and 45 every 2 hours starting with the midnight hour in every day",
		"every minute every 3 hours from the 1 am hour thru the 10 pm hour in every day",
		"every minute every 2 hours from the midnight hour thru the 10 am hour and during the 10 pm hour in every day",
		"at minutes 0, 15, 30, and 45 past the hour on Monday (every 15 minutes)",
		// descriptions of days and years
		"at midnight on the 1st thru 5th and 25th thru 31st of the month; the 29th, 30th, and 31st run only in months that have them",
		"at midnight on the 1st, 3rd, 5th, … 31st of the month (every 2 days, starting over each month); the 29th and 31st run only in months that have them",
		"at midnight on the 1st, the weekday nearest the 15th, and 3 days before the last day of the month",
		"at noon, 3 days before the last day of the month", "every second 3 days before the last day of the month",
		"at midnight 30 days before the last day of the month; it runs only in months of 31 days",
		"at 12 am on Friday thru Monday", "at 12 am on Monday and the third Friday", "every Monday and second Friday",
		"at 12 am on the 13th of the month when it falls on Friday", "at 12 am on the 1st of the month or on any Monday and any third Friday",
		"at 12 am on the 1st, 6th, and 31st of the month when it falls on Monday",
		"at midnight every day in year 2027", "at midnight every day in years 2027, 2034, 2041, … 2097 (every 7 years)",
		"in year 5", "in year 2027, 3 days before the last day of the month", "monthly on Monday and the third Friday",
		"on the 30th of the month; the 31st runs only in months that have one",
		"at midnight on the 25th thru 5th of the month", "at midnight every day in years 2027 thru 2030 and 2035",
		"at midnight every day in years 2027 and 2029 thru 2031", "at midnight on the 1st and 15th of the month (every 2 days)",
		"at midnight every day in years 2027, 2034, 2041, … 2097 (every 8 years)",
		// other wordings
		"daily 9 a.m.", "17:30 on the 1st, 2nd, and last Friday", "on the first and the 3rd Friday and the last Monday",
		"on the 1st and the 3rd Friday", "in years 2027 and 2029, 9 am", "every 60 minutes, starting over each hour",
		// odd characters
		"every 5 minuteſ", "evry – 5", "daily \xff", "İ daily", "daily\x00", "every 9223372036854775807 minutes",
	} {
		f.Add(text)
		f.Add(langEnglish + " " + text)
	}
	full := New(cron.FullParser().WithHashKey("key"))
	// a parser that joins the day fields by either, with a year, for the texts
	// that the first one refuses
	either := New(cron.MustNewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Year |
		cron.Extended | cron.DowOrDom | cron.StepWildcard))
	f.Fuzz(func(t *testing.T, text string) {
		for _, p := range []Parser{full, either} {
			checkText(t, p, text)
		}
	})
}

// checkText verifies what p gives for text.
func checkText(t *testing.T, p Parser, text string) {
	t.Helper()
	sched, err := p.Parse(text)
	if (sched == nil) == (err == nil) {
		t.Fatalf("Parse(%q) = %v, %v", text, sched, err)
	}
	switch {
	case !isEnglish(text):
		checkWrapped(t, p, text, sched, err)
	case err != nil:
		checkEnglishError(t, text, err)
	}
	if err == nil {
		checkSpec(t, p, text)
	}
}

// checkWrapped verifies that Parse gave sched and err for text, which is not
// in English, as the wrapped parser does.
func checkWrapped(t *testing.T, p Parser, text string, sched cron.Schedule, err error) {
	t.Helper()
	want, wantErr := p.cron.Parse(text)
	if !reflect.DeepEqual(sched, want) || !reflect.DeepEqual(err, wantErr) {
		t.Fatalf("Parse(%q) = %v, %v, want the wrapped parser's %v, %v", text, sched, err, want, wantErr)
	}
}

// checkSpec verifies that Spec gives the same for text twice.
func checkSpec(t *testing.T, p Parser, text string) {
	t.Helper()
	spec, err := p.Spec(text)
	again, againErr := p.Spec(text)
	if spec != again || (err == nil) != (againErr == nil) {
		t.Errorf("Spec(%q) = %q, %v and %q, %v", text, spec, err, again, againErr)
	}
}

// checkEnglishError verifies that err, for a text in English, has one parse
// error, at words of the text. The error for any other text is the wrapped
// parser's.
func checkEnglishError(t *testing.T, text string, err error) {
	t.Helper()
	var errs *cron.ParseErrors
	if !errors.As(err, &errs) || len(*errs) != 1 {
		t.Fatalf("Parse(%q): the error is %v", text, err)
	}
	e := (*errs)[0]
	if e.Spec != text || e.Len == 0 || text[e.Offset:e.Offset+e.Len] != e.Got {
		t.Errorf("Parse(%q): the error is %+v", text, e)
	}
}
