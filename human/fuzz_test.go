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
		// odd characters
		"every 5 minuteſ", "evry – 5", "daily \xff", "İ daily", "daily\x00", "every 9223372036854775807 minutes",
	} {
		f.Add(text)
		f.Add(langEnglish + " " + text)
	}
	p := New(cron.FullParser().WithHashKey("key"))
	f.Fuzz(func(t *testing.T, text string) {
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
	})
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
