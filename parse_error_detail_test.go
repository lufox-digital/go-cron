// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"strings"
	"testing"
)

func TestParseErrorMessage(t *testing.T) {
	errs := parseErrors(t, NewParser(stdFields), "60 * 32 13 *")
	if got, want := errs[1].Message(), "day of the month: 32 is out of range, valid values are 1 through 31"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	errs = parseErrors(t, NewParser(stdFields), "* * * *")
	if got, want := errs[0].Message(), "found 4 fields, expected 5"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestParseErrorsDetail(t *testing.T) {
	const (
		minute60 = "minute: 60 is out of range, valid values are 0 through 59"
		count4   = "found 4 fields, expected 5"
	)
	tests := []struct {
		name, spec string
		want       []string
	}{
		{"one error", "0 25 * * *", []string{
			"0 25 * * *",
			"  |- hour: 25 is out of range, valid values are 0 through 23",
		}},
		{"three errors", "60 * 32 13 *", []string{
			"60 * 32 13 *",
			"|    |  |- month: 13 is out of range, valid values are 1 through 12",
			"|    |",
			"|    |- day of the month: 32 is out of range, valid values are 1 through 31",
			"|",
			"|- " + minute60,
		}},
		{"missing field", "60 * * *", []string{
			"60 * * *",
			"|        |- " + count4,
			"|",
			"|- " + minute60,
		}},
		{"extra fields", "* * * * * 60 x", []string{
			"* * * * * 60 x",
			"          |- found 7 fields, expected 5",
		}},
		{"same place", "x-/0 * * * *", []string{
			"x-/0 * * * *",
			"| ||- minute: step 0 is too small, the minimum is 1",
			"| |",
			"| |- minute: the range has no end",
			"|",
			`|- minute: "x" is not a number`,
		}},
		{"two errors share a marker", "--/x * * * *", []string{
			"--/x * * * *",
			"|  |- minute: \"x\" is not a number",
			"|",
			"|- minute: \"--\" has too many hyphens",
			"|- minute: the range has no start",
		}},
		{"two bytes are one column", "é 60 * * *", []string{
			"é 60 * * *",
			"| |- hour: 60 is out of range, valid values are 0 through 23",
			"|",
			`|- minute: "é" is not a number`,
		}},
		{"tab and control character", "*\t\x1b\u202e\xff * * 8", []string{
			"* ??\uFFFD * * 8",
			"  |       |- day of the week: 8 is out of range, valid values are 0 through 7 or SUN through SAT",
			"  |",
			`  |- hour: "\x1b\u202e\xff" is not a number`,
		}},
		{"time zone", "TZ=Foo/Bar * * * * *", []string{
			"TZ=Foo/Bar * * * * *",
			`   |- unknown time zone "Foo/Bar"`,
		}},
		{"empty", "", []string{`"": the spec is empty`}},
		{"too long", strings.Repeat("x", MaxSpecLength+1), []string{
			`the spec is 1025 bytes long, the limit is 1024: the excess starts "x"`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := parseErrors(t, NewParser(stdFields), tt.spec)
			if got, want := errs.Detail(), strings.Join(tt.want, "\n"); got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// A spec of 1 KB can hold hundreds of errors, and each one's line is as long
// as the spec.
func TestParseErrorsDetailLimit(t *testing.T) {
	errs := parseErrors(t, NewParser(stdFields), strings.Repeat("x,", 500)+" * * * *")
	got := errs.Detail()
	if n := strings.Count(got, "|- "); n != 20 {
		t.Errorf("%d errors, want 20", n)
	}
	if !strings.HasSuffix(got, "\n(and 480 more)") {
		t.Errorf("no count of the rest: %q", got[len(got)-40:])
	}
}

// A caller can change the errors or make their own.
func TestParseErrorsDetailChanged(t *testing.T) {
	for _, errs := range []*ParseErrors{
		{},
		{{Kind: ErrOutOfRange, Spec: "x", Offset: 99}},
		{{Kind: ErrOutOfRange, Spec: "x", Offset: -5}, {Kind: ErrOutOfRange, Offset: 3}},
	} {
		if errs.Detail() == "" {
			t.Errorf("no text for %v", errs)
		}
	}
}
