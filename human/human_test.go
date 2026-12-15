// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

const standardFields = cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow

// en returns text with the mark of a text in English.
func en(text string) string { return "@lang-en " + text }

// parseError returns the parse error in err, which has to be the only one.
func parseError(t *testing.T, text string, err error) *cron.ParseError {
	t.Helper()
	var errs *cron.ParseErrors
	if !errors.As(err, &errs) || len(*errs) != 1 {
		t.Fatalf("%q: got the error %v, want one parse error", text, err)
	}
	return (*errs)[0]
}

// TestCronSpecs verifies that a cron spec gives what the wrapped parser gives.
func TestCronSpecs(t *testing.T) {
	t.Parallel()
	parsers := map[string]cron.Parser{
		"standard": cron.StandardParser(),
		"full":     cron.FullParser().WithHashKey("key"),
		"robfig":   cron.MustNewParser(standardFields | cron.Descriptor | cron.RobfigCompat),
		"second":   cron.MustNewParser(cron.Second | standardFields),
	}
	specs := []string{
		"* * * * *", "*/5 * * * *", "0 9 * * MON-FRI", "0 0 1,15 jan,JUL ?", "5-55/10 0 * * *", "0 22-2 * * *",
		"30 0 9 * * *", "0 9 * * * 2030", "0 0 L * *", "0 0 LW * *", "0 0 L-3 * *", "0 0 15W * *",
		"0 0 * * FRI#3", "0 0 * * MON#L", "H * * * *", "H(0-29)/10 H * * *", "0 0 13 * 5", "*/60 * * * *",
		"@daily", "@every 5m", "@every 500ms", "@every_aligned 7m", "@triggered",
		"TZ=Asia/Tokyo 0 9 * * *", "CRON_TZ=America/New_York @daily", `TZ="UTC" 0 9 * * *`,
		// errors
		"", " ", strings.Repeat("1", cron.MaxSpecLength+1), "60 * * * *", "x 25 * * *", "* * *", "5", "1 2 3", "mon fri", "MON-FRI",
		"@dayly", "@every 5 minutes", "TZ=Nowhere 0 9 * * *", "TZ=UTC", "TZ=UTC 1 2 3", "1,,2 - 5/ 3 4", "0 0 * * MON#9", "0 0 ? * 8",
	}
	for name, p := range parsers {
		h := human.New(p)
		for _, spec := range specs {
			got, gotErr := h.Parse(spec)
			want, wantErr := p.Parse(spec)
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(gotErr, wantErr) {
				t.Errorf("%s, %q:\n got %v, %v\nwant %v, %v", name, spec, got, gotErr, want, wantErr)
			}
			gotSpec, gotErr := h.Spec(spec)
			if wantErr == nil && gotSpec != spec || !reflect.DeepEqual(gotErr, wantErr) {
				t.Errorf("%s: Spec(%q) = %q, %v", name, spec, gotSpec, gotErr)
			}
		}
	}
}

// TestParseNamed verifies that H takes its value from the job's name. The
// minutes are those of ExampleNewParser_hash.
func TestParseNamed(t *testing.T) {
	t.Parallel()
	c := cron.New(cron.WithParser(human.New(cron.FullParser())), cron.WithLocation(time.UTC))
	for name, want := range map[string]int{"job-a": 54, "job-b": 23} {
		id, err := c.AddFunc("H * * * *", func() {}, cron.WithName(name))
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Entry(id).Schedule.Next(time.Now()).Minute(); got != want {
			t.Errorf("%s runs at minute %d, want %d", name, got, want)
		}
	}
}

func TestUnknownText(t *testing.T) {
	t.Parallel()
	h := human.New(cron.StandardParser())
	for _, text := range []string{en("evry 5 minutes"), en("TZ=UTC evry 5 minutes"), en("evry")} {
		sched, err := h.Parse(text)
		if sched != nil || !errors.Is(err, human.ErrUnknownWord) {
			t.Errorf("Parse(%q) = %v, %v", text, sched, err)
		}
		e := parseError(t, text, err)
		if want := strings.Index(text, "evry"); e.Got != "evry" || e.Offset != want || e.Len != 4 || e.Spec != text {
			t.Errorf("%q: got %+v", text, e)
		}
	}
}

// TestNoStandardFields verifies that English needs the five standard fields.
func TestNoStandardFields(t *testing.T) {
	t.Parallel()
	h := human.New(cron.MustNewParser(cron.Hour | cron.Dom | cron.Month | cron.Dow))
	if _, err := h.Parse("9 * * *"); err != nil {
		t.Error(err)
	}
	_, err := h.Parse(en("daily"))
	if !errors.Is(err, human.ErrNoStandardFields) {
		t.Errorf("got %v", err)
	}
}

// TestLanguageMark verifies that a text is read as English only after its mark,
// which comes before a time zone.
func TestLanguageMark(t *testing.T) {
	t.Parallel()
	p := cron.FullParser()
	h := human.New(p)
	// at the length limit
	long := en("daily") + strings.Repeat(" ", cron.MaxSpecLength-len(en("daily")))
	for _, text := range []string{
		"daily", "weekdays at 6pm", "mon fri", "0 9 1 1 Monday", "", "@daily", "@lang", long + " ", " " + long,
		"\v@lang-en daily", " @lang-en daily",
	} {
		want, wantErr := p.Parse(text)
		if got, err := h.Parse(text); !reflect.DeepEqual(got, want) || !reflect.DeepEqual(err, wantErr) {
			t.Errorf("Parse(%q) = %v, %v, want %v, %v", text, got, err, want, wantErr)
		}
	}
	for text, want := range map[string]string{
		long:                         "0 0 * * *",
		" \n@lang-en daily":          "0 0 * * *",
		"@lang-en CRON_TZ=UTC daily": "CRON_TZ=UTC 0 0 * * *",
		"@lang-en \tdaily":           "0 0 * * *",
		"\t\f\r@lang-en daily":       "0 0 * * *",
	} {
		if got, err := h.Spec(text); err != nil || got != want {
			t.Errorf("Spec(%q) = %q, %v, want %q", text, got, err, want)
		}
	}
	for _, tt := range []struct {
		text       string
		kind       cron.ParseKindError
		got, offer string
	}{
		{"@lang-fr daily", human.ErrLanguageUnsupported, "fr", ""},
		{"@lang-eng daily", human.ErrLanguageUnsupported, "eng", ""},
		{"@lang-FR daily", human.ErrLanguageUnsupported, "FR", ""},
		{"  @lang-de", human.ErrLanguageUnsupported, "de", ""},
		{"@lang-endaily", human.ErrUnknownWord, "endaily", ""},
		{"@lang-e daily", human.ErrUnknownWord, "e", ""},
		{"@lang-en, daily", human.ErrUnknownWord, "en,", ""},
		{"@lang-en\u0085 daily", human.ErrUnknownWord, "en\u0085", ""},
		{"@lang-e1 daily", human.ErrUnknownWord, "e1", ""},
		{"@lang- daily", human.ErrMissingWord, "@lang-", ""},
		{"@LANG-EN daily", human.ErrUnknownWord, "@LANG-EN", "@lang-en"},
		{"@lang-En daily", human.ErrUnknownWord, "@lang-En", "@lang-en"},
		{"@lang-en", human.ErrMissingWord, "@lang-en", ""},
		{"@lang-en  ", human.ErrMissingWord, "@lang-en", ""},
		{"\n @lang-en TZ=UTC", human.ErrMissingWord, "@lang-en TZ=UTC", ""},
		{"@lang-en TZ=UTC ", human.ErrMissingWord, "@lang-en TZ=UTC", ""},
		{" @lang-en evry 5 minutes", human.ErrUnknownWord, "evry", "every"},
		{"@lang-en TZ=Nowhere", cron.ErrTimeZoneUnknown, "Nowhere", ""},
		{"CRON_TZ=UTC @lang-en daily", human.ErrMisplacedWord, "CRON_TZ=UTC", ""},
		{"\t\f\r@lang-en CRON_TZ=UTC", human.ErrMissingWord, "@lang-en CRON_TZ=UTC", ""},
		{"TZ=UTC  @LANG-EN daily", human.ErrUnknownWord, "@LANG-EN", "@lang-en"},
		{"TZ=UTC @lang-fr daily", human.ErrLanguageUnsupported, "fr", ""},
		{"TZ=UTC @lang- daily", human.ErrMissingWord, "@lang-", ""},
		{"@lang-en TZ=UTC  daily", cron.ErrTimeZoneUnknown, "UTC ", ""},
	} {
		_, err := h.Parse(tt.text)
		if !errors.Is(err, tt.kind) {
			t.Errorf("Parse(%q): got %v, want the kind %s", tt.text, err, tt.kind)
			continue
		}
		e := parseError(t, tt.text, err)
		if e.Got != tt.got || tt.text[e.Offset:e.Offset+e.Len] != tt.got || e.Suggestion != tt.offer {
			t.Errorf("Parse(%q): got the words %q and the suggestion %q in %v, want %q and %q",
				tt.text, e.Got, e.Suggestion, err, tt.got, tt.offer)
		}
	}
}
