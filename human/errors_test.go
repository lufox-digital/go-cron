// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func TestErrors(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		text string
		kind cron.ParseKindError
		want string
	}{
		{"evry 5 minutes", human.ErrUnknownWord, `"evry" is not a word for a schedule, did you mean "every"?`},
		{"at 9 am in 2027", human.ErrUnknownWord, `"2027" is not a word for a schedule, did you mean "year 2027"?`},
		{"on the first Monday, Wednesday and Friday", human.ErrMisplacedWord, `"Wednesday and Friday" is a second choice of days`},
		{"on the third Friday at 9 am on Monday", human.ErrMisplacedWord, `"on Monday" is a second choice of days`},
		{"daily at 9am at 5pm", human.ErrMisplacedWord, `"at 5pm" is a second time`},
		{"at 9:30 am at noon", human.ErrMisplacedWord, `"at noon" is a second time`},
		{"from Unix epoch daily", human.ErrMisplacedWord, `"from" does not fit here`},
		{"at 9 am during the 9 am hour", human.ErrMisplacedWord, `"during" does not fit here`},
		{"at 9 am with the 9 am hour", human.ErrMisplacedWord, `"with" does not fit here`},
		{"starting over each", human.ErrMissingWord, `something is missing after "each"`},
		{"daily thru", human.ErrMisplacedWord, `"thru" does not fit here`},
		{"at 9 am every 5 minutes", human.ErrMisplacedWord, `"at 9 am" does not go with "every 5 minutes"`},
		{"every", human.ErrMissingWord, `something is missing after "every"`},
		{"daily at 25:00", human.ErrTimeInvalid, `"25:00" is not a time`},
		{"daily at 9", human.ErrTimeInvalid, `"9" could be in the morning or in the evening, write "9 am" or "9 pm"`},
		{"every 7 minutes", human.ErrUneven, `"every 7 minutes" does not come out even in an hour, write ` +
			`"every 7 minutes, starting over each hour", "every 7 minutes from Unix epoch" or "every 7 minutes from when scheduling started"`},
		{"every 5 months", human.ErrUneven, `"every 5 months" does not come out even in a year, write "every 5 months, starting over each year"`},
		{"at 9 am and 5:30 pm", human.ErrNoCronForm, `"9 am and 5:30 pm" needs more than one schedule, because the minutes differ`},
		{"at 9:00:30 am and 5:00:45 pm", human.ErrNoCronForm, `"9:00:30 am and 5:00:45 pm" needs more than one schedule, because the seconds differ`},
		{"at 9:00:30 am and 5:30:45 pm", human.ErrNoCronForm, `"9:00:30 am and 5:30:45 pm" needs more than one schedule, because the minutes and seconds differ`},
		{"every minute from 5 pm thru 9:59 am on Monday", human.ErrNoCronForm, `"5 pm thru 9:59 am" runs past midnight, ` +
			`which a cron spec can't carry into the next day when days, months or years are named; ` +
			`write the hours after midnight and the hours before it as two ranges`},
		{"at minutes 50 thru 10 during the 9 am hour", human.ErrNoCronForm, `"50 thru 10" runs past the end of the hour, ` +
			`which a cron spec can't carry into the next hour when hours, days, months or years are named; ` +
			`write two ranges, "0 thru 10 and 50 thru 59"`},
		{"on the 22nd thru 3rd in January", human.ErrNoCronForm, `"22nd thru 3rd" runs past the end of the month, ` +
			`which a cron spec can't carry into the next month when months or years are named; ` +
			`write two ranges, "1st thru 3rd and 22nd thru 31st"`},
		{"at seconds 50 thru 10 within minute 30", human.ErrNoCronForm, `"50 thru 10" runs past the end of the minute, ` +
			`which a cron spec can't carry into the next minute when minutes, hours, days, months or years are named; ` +
			`write two ranges, "0 thru 10 and 50 thru 59"`},
		{"every 15 minutes from 9 am to 5 pm on weekdays", human.ErrMisplacedWord, `"from 9 am to 5 pm" does not go with ` +
			`"every 15 minutes"; a range of hours follows "every minute", "every hour" or "every N hours", ` +
			`as in "at minutes 0 and 30 in every hour from 9 am thru 5 pm"`},
		{"every hour on weekdays from 9 am to 5 pm", human.ErrMisplacedWord, `"from 9 am to 5 pm" has to come directly after "every hour", ` +
			`with no comma or other words between them`},
		{"every hour, from 9 am to 5 pm", human.ErrMisplacedWord, `"from 9 am to 5 pm" has to come directly after "every hour", ` +
			`with no comma or other words between them`},
		{"every minute in January from 9 am thru 5:59 pm", human.ErrMisplacedWord, `"from 9 am thru 5:59 pm" has to come directly after "every minute", ` +
			`with no comma or other words between them`},
		{"every minute on Monday from 9 am thru 5 pm", human.ErrMisplacedWord, `"from 9 am thru 5 pm" has to come directly after "every minute", ` +
			`with no comma or other words between them`},
		{"every 2 hours on Monday from 9 am thru 4 pm", human.ErrMisplacedWord, `"from 9 am thru 4 pm" has to come directly after "every 2 hours", ` +
			`with no comma or other words between them`},
		{"at minutes 0 and 30 in every hour on Monday from 9 am thru 5 pm", human.ErrMisplacedWord, `"from 9 am thru 5 pm" has to come directly after "at minutes 0 and 30 in every hour", ` +
			`with no comma or other words between them`},
		{"hourly on weekdays from 9 am to 5 pm", human.ErrMisplacedWord, `"from 9 am to 5 pm" does not go with "hourly"; ` +
			`a range of hours follows "every minute", "every hour" or "every N hours", ` +
			`as in "at minutes 0 and 30 in every hour from 9 am thru 5 pm"`},
		{"every hour from 9 am thru 11 am on Monday from 2 pm thru 5 pm", human.ErrMisplacedWord, `"from 2 pm thru 5 pm" does not go with ` +
			`"every hour from 9 am thru 11 am"; a range of hours follows "every minute", "every hour" or "every N hours", ` +
			`as in "at minutes 0 and 30 in every hour from 9 am thru 5 pm"`},
		{"at 9 am from 9 am thru 5 pm", human.ErrMisplacedWord, `"from 9 am thru 5 pm" does not go with "at 9 am"; ` +
			`a range of hours follows "every minute", "every hour" or "every N hours", ` +
			`as in "at minutes 0 and 30 in every hour from 9 am thru 5 pm"`},
		{"every minute from 9 thru 5:59 pm", human.ErrTimeInvalid, `"9" could be in the morning or in the evening, write "9 am" or "9 pm"`},
		{
			"every minute from 9:00 thru 5:59 pm", human.ErrTimeInvalid,
			`"9:00" could be in the morning or in the evening, write "9:00 am" or "9:00 pm"`,
		},
		{"every minute during the 9 hour", human.ErrTimeInvalid, `"9" could be in the morning or in the evening, write "9 am" or "9 pm"`},
		{"every minute during the 17:00 hour", human.ErrTimeInvalid, `"17:00" needs "am" or "pm" to name an hour, as in "the 5 pm hour"`},
		{"daily New York time, 5 hours behind Nowhere time", cron.ErrTimeZoneUnknown, `unknown time zone "Nowhere"`},
		{"at 9:00:30 am", cron.ErrOptionRequired, `"at 9:00:30 am" needs the parse option Second or SecondOptional`},
		{"on the 32nd", cron.ErrOutOfRange, `day of the month: 32nd is out of range, valid values are 1 through 31`},
		{"every 0 minutes", cron.ErrStepNotPositive, `step 0 is too small, the minimum is 1`},
		{"daily in America/New_Yrok", cron.ErrTimeZoneUnknown, `unknown time zone "America/New_Yrok"`},
		{"last day of month", cron.ErrOptionRequired, `day of the month: "last day" needs the parse option DomL`},
		{"on the 1st and the last weekday", cron.ErrOptionRequired, `day of the month: "last weekday" needs the parse option DomW`},
		{"on the third Friday", cron.ErrOptionRequired, `day of the week: "third Friday" needs the parse option DowNth`},
		{"on the 1st or on any Monday", cron.ErrOptionRequired, `"or on any Monday" needs the parse option DowOrDom`},
	} {
		text := en(tt.text)
		h := human.New(cron.StandardParser())
		_, err := h.Parse(text)
		if !errors.Is(err, tt.kind) {
			t.Errorf("%q: got %v, want the kind %s", tt.text, err, tt.kind)
			continue
		}
		e := parseError(t, text, err)
		if got := e.Message(); got != tt.want {
			t.Errorf("%q:\n got %s\nwant %s", tt.text, got, tt.want)
		}
		if e.Spec != text || text[e.Offset:e.Offset+e.Len] != e.Got {
			t.Errorf("%q: the words %q are not at %d in %q", tt.text, e.Got, e.Offset, e.Spec)
		}
		if _, specErr := h.Spec(text); specErr == nil || specErr.Error() != err.Error() {
			t.Errorf("%q: Spec gives the error %v", tt.text, specErr)
		}
	}
}

// TestParserRejects verifies the error for a spec that the wrapped parser
// rejects: it is about the text.
func TestParserRejects(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		parser  cron.Parser
		text    string
		kind    cron.ParseKindError
		options []string
		want    string
	}{
		{
			cron.StandardParser().WithMinEveryInterval(time.Hour), "every 7 minutes from Unix epoch",
			cron.ErrIntervalTooShort, nil, `every 7 minutes is shorter than the minimum, 1h0m0s`,
		},
		{
			cron.MustNewParser(standardFields), "every 2 days",
			cron.ErrOptionRequired,
			[]string{"Descriptor"},
			`"every 2 days" needs the parse option Descriptor`,
		},
		{
			cron.MustNewParser(standardFields | cron.StrictDays), "on the 31st in February",
			cron.ErrNeverOccurs, nil, `day of the month: "31st" matches no day when the month is "February"`,
		},
		{
			cron.MustNewParser(standardFields | cron.StrictDays), "at noon on the 30th and 31st in Feb",
			cron.ErrNeverOccurs, nil, `day of the month: "30th and 31st" matches no day when the month is "Feb"`,
		},
	} {
		text := en(tt.text)
		_, err := human.New(tt.parser).Parse(text)
		if !errors.Is(err, tt.kind) {
			t.Errorf("%q: got %v, want the kind %s", tt.text, err, tt.kind)
			continue
		}
		e := parseError(t, text, err)
		if got := e.Message(); got != tt.want {
			t.Errorf("%q:\n got %s\nwant %s", tt.text, got, tt.want)
		}
		if !slices.Equal(e.Options, tt.options) || text[e.Offset:e.Offset+e.Len] != e.Got {
			t.Errorf("%q: %+v", tt.text, e)
		}
	}
}

func TestSuggestions(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"evry 5 minutes":                    "every",
		"every Mnday":                       "Monday",
		"at Mnday":                          "", // "at Monday" is no better
		"every Mondya":                      "Monday",
		"every 5 minuets":                   "minutes",
		"every 5 mniutes":                   "minutes",
		"daily in Jannuary":                 "January",
		"daily in Juny":                     "", // June or July
		"dayly":                             "daily",
		"every 30 secnds":                   "seconds",
		"the secnd Friday":                  "second",
		"every xyzzy":                       "",
		"every minute duirng the 9 am hour": "during",
		"on the":                            "",
		"daily on abc":                      "",

		"at 9 am in 2027":                 "year 2027",
		"every Monday in 2027 at 9 am":    "year 2027",
		"in 2027, every Monday":           "year 2027",
		"in 2027 and 2029":                "years 2027",
		"in 2027, 2028, and 2030 at 9 am": "years 2027",
		"in 2027 thru 2029":               "years 2027",
		"in 2027, 2034, 2041, … 2097":     "years 2027",
		"in 99999999999999999999":         "", // not a year
		"on 2027":                         "",
	} {
		_, err := human.New(cron.StandardParser()).Parse(en(text))
		if got := parseError(t, text, err).Suggestion; got != want {
			t.Errorf("%q: got the suggestion %q, want %q", text, got, want)
		}
	}
}

// TestSuggestionWithinLimit verifies that no suggestion makes the text longer
// than cron.MaxSpecLength.
func TestSuggestionWithinLimit(t *testing.T) {
	t.Parallel()
	text := en("evry day")
	for _, tt := range []struct {
		pad  int
		want string
	}{
		{cron.MaxSpecLength - len(text) - 1, "every"}, // the suggestion fills it
		{cron.MaxSpecLength - len(text), ""},          // one byte too long
	} {
		padded := text + strings.Repeat(" ", tt.pad)
		_, err := human.New(cron.StandardParser()).Parse(padded)
		if got := parseError(t, padded, err).Suggestion; got != tt.want {
			t.Errorf("%d bytes: got the suggestion %q, want %q", len(padded), got, tt.want)
		}
	}
}

// TestLanguageMessages verifies the text of the errors about the mark.
func TestLanguageMessages(t *testing.T) {
	t.Parallel()
	h := human.New(cron.StandardParser())
	for text, want := range map[string]string{
		"@lang-fr daily":        `language "fr" is not supported`,
		"@lang-endaily":         `"endaily" is not a language code, which has 2 or 3 letters`,
		"@lang- daily":          `the language code is missing after "@lang-"`,
		"@LANG-EN daily":        `"@LANG-EN" has to be in lower case, did you mean "@lang-en"?`,
		"TZ=UTC @lang-en daily": `"TZ=UTC" comes after "@lang-en"`,
	} {
		_, err := h.Parse(text)
		if got := parseError(t, text, err).Message(); got != want {
			t.Errorf("%q:\n got %s\nwant %s", text, got, want)
		}
	}
}
