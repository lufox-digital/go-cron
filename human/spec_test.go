// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// specTest is a text in English and the cron spec it stands for.
type specTest struct{ text, want string }

func checkSpecs(t *testing.T, p cron.Parser, tests []specTest) {
	t.Helper()
	h := human.New(p)
	for _, tt := range tests {
		text := en(tt.text)
		got, err := h.Spec(text)
		if err != nil || got != tt.want {
			t.Errorf("Spec(%q) = %q, %v, want %q", text, got, err, tt.want)
			continue
		}
		if _, err := h.Parse(text); err != nil {
			t.Errorf("Parse(%q): %v", text, err)
		}
	}
}

// errorTest is a text that can't be read, what is wrong with it, and where.
type errorTest struct {
	text string
	kind cron.ParseKindError
	got  string
}

func checkErrors(t *testing.T, p cron.Parser, tests []errorTest) {
	t.Helper()
	for _, tt := range tests {
		text := en(tt.text)
		sched, err := human.New(p).Parse(text)
		if sched != nil || !errors.Is(err, tt.kind) {
			t.Errorf("Parse(%q) = %v, %v, want the kind %s", text, sched, err, tt.kind)
			continue
		}
		if e := parseError(t, text, err); e.Got != tt.got || text[e.Offset:e.Offset+e.Len] != e.Got {
			t.Errorf("%q: got the words %q in %q, want %q", text, e.Got, err, tt.got)
		}
	}
}

func TestSpec(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"daily", "0 0 * * *"},
		{"every day", "0 0 * * *"},
		{"daily at 9:30am", "30 9 * * *"},
		{"at 9:30 am every day", "30 9 * * *"},
		{"at 9:30am", "30 9 * * *"},
		{"at 9 am and 5 pm", "0 9,17 * * *"},
		{"at 5 pm and 9 am", "0 9,17 * * *"},
		{"at 9 am, 1 pm, and 5 pm", "0 9,13,17 * * *"},
		{"at 9 am and 9:30 am", "0,30 9 * * *"},
		{"at 9 am, 9:30 am, 5 pm and 5:30 pm", "0,30 9,17 * * *"},
		{"at 9:00 am and 17:00", "0 9,17 * * *"},
		{"at 0:30 and 12:30 am", "30 0 * * *"},
		{"at noon, 1st of the month", "0 12 1 * *"},
		{"at 9:30:15 am", "15 30 9 * * *"},
		{"at 17:30", "30 17 * * *"},
		{"at noon", "0 12 * * *"},
		{"at midnight and noon", "0 0,12 * * *"},
		{"weekdays at 6pm", "0 18 * * 1-5"},
		{"at 6pm on weekdays", "0 18 * * 1-5"},
		{"every weekday", "0 0 * * 1-5"},
		{"weekends", "0 0 * * 0,6"},
		{"on the 1st, at noon", "0 12 1 * *"},
		{"every Monday at noon", "0 12 * * 1"},
		{"Mondays", "0 0 * * 1"},
		{"on Monday, Wednesday, Friday", "0 0 * * 1,3,5"},
		{"at 9 am on Monday, Wednesday, and Friday", "0 9 * * 1,3,5"},
		{"mon and fri", "0 0 * * 1,5"},
		{"Monday thru Friday at 9 am", "0 9 * * 1-5"},
		{"mon to fri at 9 am", "0 9 * * 1-5"},
		{"on Friday through Monday", "0 0 * * 5-1"},
		{"first day of month at midnight", "0 0 1 * *"},
		{"on the 1st of the month", "0 0 1 * *"},
		{"on the 1st and 15th of the month", "0 0 1,15 * *"},
		{"on the 1st and the last day of every month", "0 0 1,L * *"},
		{"last day of the month", "0 0 L * *"},
		{"last weekday", "0 0 LW * *"},
		{"on the weekday nearest the 15th", "0 0 15W * *"},
		{"at 9 am on the third Friday", "0 9 * * 5#3"},
		{"the last Friday of the month", "0 0 * * 5#L"},
		{"in January and June", "0 0 * 1,6 *"},
		{"at 9 am on the 1st of the month in Nov thru February", "0 9 1 11-2 *"},
		// twelve o'clock
		{"at 12 am", "0 0 * * *"},
		{"at 12:30 am", "30 0 * * *"},
		{"at 12 pm", "0 12 * * *"},
		{"at 0:30", "30 0 * * *"},
		// case, spaces and commas
		{"  Daily  AT 9AM ", "0 9 * * *"},
		{"on monday , wednesday,friday", "0 0 * * 1,3,5"},
		{"daily\tat\n9 Am", "0 9 * * *"},
	})
}

// TestSpecLayout verifies that a spec has the fields that the parser wants.
func TestSpecLayout(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		options    cron.ParseOption
		want, wish string // at 9 am, at 9:00:30 am
	}{
		{standardFields, "0 9 * * *", ""},
		{standardFields | cron.Second, "0 0 9 * * *", "30 0 9 * * *"},
		{standardFields | cron.SecondOptional, "0 9 * * *", "30 0 9 * * *"},
		{standardFields | cron.Year, "0 9 * * * *", ""},
		{standardFields | cron.YearOptional, "0 9 * * *", ""},
		{standardFields | cron.Second | cron.Year, "0 0 9 * * * *", "30 0 9 * * * *"},
	} {
		p := cron.MustNewParser(tt.options)
		checkSpecs(t, p, []specTest{{"daily at 9 am", tt.want}})
		if tt.wish != "" {
			checkSpecs(t, p, []specTest{{"daily at 9:00:30 am", tt.wish}})
			continue
		}
		_, err := human.New(p).Parse(en("daily at 9:00:30 am"))
		if !errors.Is(err, cron.ErrOptionRequired) {
			t.Errorf("%v, seconds: %v", tt.options, err)
		}
	}
}

func TestSpecErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at 9", human.ErrTimeInvalid, "9"},
		{"daily at 25:00", human.ErrTimeInvalid, "25:00"},
		{"daily at 24:00", human.ErrTimeInvalid, "24:00"},
		{"at 9:60 am", human.ErrTimeInvalid, "9:60 am"},
		{"at 9:30:60", human.ErrTimeInvalid, "9:30:60"},
		{"at 9:5 am", human.ErrTimeInvalid, "9:5 am"},
		{"at 13 pm", human.ErrTimeInvalid, "13 pm"},
		{"at 9am pm", human.ErrTimeInvalid, "9am pm"},
		{"at 5:00 and 6:00 pm", human.ErrTimeInvalid, "5:00"},
		{"at 9:00, 10:00, and 11:00 pm", human.ErrTimeInvalid, "9:00"},
		{"at 6:00 pm and 5:00", human.ErrTimeInvalid, "5:00"},
		{"at 0 am", human.ErrTimeInvalid, "0 am"},
		{"at 99999999999999999999 am", human.ErrTimeInvalid, "99999999999999999999 am"},
		{"at 9 am and 5:30 pm", human.ErrNoCronForm, "9 am and 5:30 pm"},
		{"at", human.ErrMissingWord, "at"},
		{"daily at", human.ErrMissingWord, "at"},
		{"at 9 am and", human.ErrMissingWord, "and"},
		{"daily,", human.ErrMissingWord, ","},
		{"at 9 am on the", human.ErrMissingWord, "the"},
		{"Monday thru", human.ErrMissingWord, "thru"},
		{"on the 1st of", human.ErrMissingWord, "of"},
		{"in", human.ErrMissingWord, "in"},
		{"on the weekday nearest the", human.ErrMissingWord, "the"},
		{"on the 32nd", cron.ErrOutOfRange, "32nd"},
		{"on the 2st", human.ErrUnknownWord, "2st"},
		{"on the 11st", human.ErrUnknownWord, "11st"},
		{"on the 12nd", human.ErrUnknownWord, "12nd"},
		{"on the 01st", human.ErrUnknownWord, "01st"},
		{"on the 0th", cron.ErrOutOfRange, "0th"},
		{"on the weekday nearest the 32nd", cron.ErrOutOfRange, "32nd"},
		{"on the 99999999999999999999th", cron.ErrOutOfRange, "99999999999999999999th"},
		{"daily at nine", human.ErrUnknownWord, "nine"},
		{"daily please", human.ErrUnknownWord, "please"},
		{"daily thru", human.ErrMisplacedWord, "thru"},
		{"on daily", human.ErrMisplacedWord, "daily"},
		{"daily at 9am at 5pm", human.ErrMisplacedWord, "at 5pm"},
		{"daily on Monday", human.ErrMisplacedWord, "on Monday"},
		{"weekdays every Monday", human.ErrMisplacedWord, "every Monday"},
		{"in January in June", human.ErrMisplacedWord, "in June"},
	})
}
