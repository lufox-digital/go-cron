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
	for _, text := range []string{"evry 5 minutes", "TZ=UTC evry 5 minutes", "evry"} {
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
	_, err := h.Parse("daily")
	if !errors.Is(err, human.ErrNoStandardFields) {
		t.Errorf("got %v", err)
	}
}
