// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Parsers for the parse error tests.
const (
	stdFields  = Minute | Hour | Dom | Month | Dow | Descriptor
	extOption  = stdFields | Extended
	hashOption = stdFields | Hash
	yearOption = stdFields | YearOptional
	strictDays = stdFields | StrictDays
)

// parseErrors returns the errors Parse gives for spec.
func parseErrors(t *testing.T, p Parser, spec string) ParseErrors {
	t.Helper()
	sched, err := p.Parse(spec)
	if sched != nil {
		t.Fatalf("Parse(%q) = %v, want no schedule", spec, sched)
	}
	var errs *ParseErrors
	if !errors.As(err, &errs) {
		t.Fatalf("Parse(%q) error is %T (%v), want *ParseErrors", spec, err, err)
	}
	if len(*errs) == 0 {
		t.Fatalf("Parse(%q) returned an empty list of errors", spec)
	}
	return *errs
}

func TestParseErrorKinds(t *testing.T) {
	std, ext, hash := NewParser(stdFields), NewParser(extOption), NewParser(hashOption)
	year, strict := NewParser(yearOption), NewParser(strictDays)
	tests := []struct {
		p                Parser
		spec             string
		kind             ParseKindError
		field, got, text string
	}{
		{std, "", ErrEmpty, "", "", "empty spec string"},
		{std, strings.Repeat("*", 1024) + "/12345", ErrTooLong, "", "/12345", "spec too long: 1030 > 1024"},
		{std, "* * * *", ErrFieldCount, "", "", "expected exactly 5 fields, found 4: [* * * *]"},
		{std, "TZ=UTC", ErrFieldCount, "", "", `missing fields after timezone in spec "TZ=UTC"`},
		{std, "TZ=UTC ", ErrFieldCount, "", "", `missing fields after timezone "UTC"`},
		{year, "0 0 1 1 * 0", ErrYearNotRecognized, "year", "0", `last field "0" does not appear to be a year (expected value >= 100)`},
		{std, "TZ=a!b * * * * *", ErrTimeZoneInvalid, "", "a!b", `invalid timezone "a!b": invalid character '!' at position 1 in timezone`},
		{std, "TZ=Foo/Bar * * * * *", ErrTimeZoneUnknown, "", "Foo/Bar", `unknown time zone "Foo/Bar": unknown time zone Foo/Bar`},
		{std, "@dayly", ErrDescriptorUnknown, "", "@dayly", `unrecognized descriptor: "@dayly"`},
		{NewParser(Minute), "@daily", ErrOptionRequired, "", "@daily", `parser does not accept descriptors: "@daily"`},
		{std, "@every 5 minutes", ErrDurationInvalid, "", "5 minutes", `failed to parse duration "@every 5 minutes": time: unknown unit " minutes" in duration "5 minutes"`},
		{std, "@every 10ms", ErrIntervalTooShort, "", "10ms", `@every duration must be at least 1s: "@every 10ms"`},
		{std, "H * * * *", ErrOptionRequired, "minute", "H", "h expressions require hash option to be enabled"},
		{std, "0 0 L * *", ErrOptionRequired, "day_of_month", "L", "extended day-of-month syntax requires DomL option (for L, L-n) or DomW option (for nW, LW) to be enabled"},
		{std, "0 0 * * 5#3", ErrOptionRequired, "day_of_week", "5#3", "#n/#L syntax requires DowNth or DowLast option to be enabled"},
		{NewParser(stdFields | DowLast), "0 0 * * 5#3", ErrOptionRequired, "day_of_week", "5#3", `#n syntax requires DowNth option: "5#3"`},
		{NewParser(stdFields | DowNth), "0 0 * * 5#L", ErrOptionRequired, "day_of_week", "5#L", `#L syntax requires DowLast option: "5#L"`},
		{NewParser(stdFields | DomW), "0 0 L-3 * *", ErrOptionRequired, "day_of_month", "L-3", `syntax L-n requires DomL option: "L-3"`},
		{NewParser(stdFields | DomW), "0 0 L * *", ErrOptionRequired, "day_of_month", "L", `syntax L requires DomL option: "L"`},
		{NewParser(stdFields | DomL), "0 0 LW * *", ErrOptionRequired, "day_of_month", "LW", `syntax LW requires DomW option: "LW"`},
		{NewParser(stdFields | DomL), "0 0 15w * *", ErrOptionRequired, "day_of_month", "15w", `extended syntax W requires DomW option: "15w"`},
		{hash, "H * * * *", ErrHashKeyRequired, "minute", "H", "h expressions require a hash key: use ParseWithHashKey or WithHashKey"},
		{strict, "0 0 31 2 *", ErrNeverOccurs, "day_of_month", "31", `day of month "31" never occurs in month "2"`},
		{std, "60 * * * *", ErrOutOfRange, "minute", "60", `beginning of range (60) above maximum (59): "60"`},
		{std, "* * 0 * *", ErrOutOfRange, "day_of_month", "0", `beginning of range (0) below minimum (1): "0"`},
		{std, "* * 5-0 * *", ErrOutOfRange, "day_of_month", "0", `end of range (0) below minimum (1): "5-0"`},
		{std, "* 5-24 * * *", ErrOutOfRange, "hour", "24", `end of range (24) above maximum (23): "5-24"`},
		{year, "0 0 1 1 * 0-100", ErrOutOfRange, "year", "0", `year (0) below minimum (1): "0-100"`},
		{year, "0 0 1 1 * 1-2147483648", ErrOutOfRange, "year", "2147483648", `year (2147483648) above maximum (2147483647): "1-2147483648"`},
		{ext, "0 0 * * 8#1", ErrOutOfRange, "day_of_week", "8", `weekday 8 out of range [0,7] in "8#1"`},
		{ext, "0 0 * * 5#6", ErrOutOfRange, "day_of_week", "6", `occurrence must be 1-5, got 6 in "5#6"`},
		{ext, "0 0 L-31 * *", ErrOutOfRange, "day_of_month", "31", `offset must be 1-30, got 31 in "L-31"`},
		{ext, "0 0 32W * *", ErrOutOfRange, "day_of_month", "32", `day must be 1-31, got 32 in "32W"`},
		{hash.WithHashKey("k"), "H(50-60) * * * *", ErrOutOfRange, "minute", "60", `end of range (60) above maximum (59): "H(50-60)"`},
		{year, "0 0 1 1 * 2030-2020", ErrReversedRange, "year", "2030-2020", `beginning of range (2030) beyond end of range (2020): "2030-2020"`},
		{std, "*/0 * * * *", ErrStepNotPositive, "minute", "0", `step of range must be a positive number: "*/0"`},
		{year, "0 0 1 1 * 2020/0", ErrStepNotPositive, "year", "0", `step of range must be a positive number: "2020/0"`},
		{hash.WithHashKey("k"), "H/0 * * * *", ErrStepNotPositive, "minute", "0", `step must be positive: "H/0"`},
		{std, "*/90 * * * *", ErrStepTooLarge, "minute", "90", `step (90) must be less than range size (60): "*/90"`},
		{year, "0 0 1 1 * 1-200000", ErrTooManyValues, "year", "1-200000", `year field selects more than 100000 years: "1-200000"`},
		{std, "x * * * *", ErrUnknownValue, "minute", "x", `failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{ext, "0 0 fooW * *", ErrUnknownValue, "day_of_month", "foo", `invalid day in "fooW": failed to parse int from "FOO": strconv.Atoi: parsing "FOO": invalid syntax`},
		{ext, "0 0 * * x#1", ErrUnknownValue, "day_of_week", "x", `invalid weekday in "x#1": failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{ext, "0 0 L-x * *", ErrUnknownValue, "day_of_month", "x", `invalid offset in "L-x": failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{hash.WithHashKey("k"), "H(x-5) * * * *", ErrUnknownValue, "minute", "x", `invalid range start in "H(x-5)": failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{hash.WithHashKey("k"), "H(5-x) * * * *", ErrUnknownValue, "minute", "x", `invalid range end in "H(5-x)": failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{hash.WithHashKey("k"), "H/x * * * *", ErrUnknownValue, "minute", "x", `invalid step in "H/x": failed to parse int from "x": strconv.Atoi: parsing "x": invalid syntax`},
		{ext, "0 0 * * 5#-1", ErrNegative, "day_of_week", "-1", `invalid occurrence number in "5#-1": negative number (-1) not allowed: "-1"`},
		{std, "1-2-3 * * * *", ErrExtraSeparator, "minute", "1-2-3", `too many hyphens: "1-2-3"`},
		{std, "1/2/3 * * * *", ErrExtraSeparator, "minute", "1/2/3", `too many slashes: "1/2/3"`},
		{year, "0 0 1 1 * 2020-2-3", ErrExtraSeparator, "year", "2020-2-3", `too many hyphens: "2020-2-3"`},
		{year, "0 0 1 1 * 2020/2/3", ErrExtraSeparator, "year", "2020/2/3", `too many slashes: "2020/2/3"`},
		{hash.WithHashKey("k"), "H/2/3 * * * *", ErrExtraSeparator, "minute", "H/2/3", `too many slashes: "H/2/3"`},
		{std, "-1 * * * *", ErrMissingPart, "minute", "", `failed to parse int from "": strconv.Atoi: parsing "": invalid syntax`},
		{ext, "0 0 * * #3", ErrMissingPart, "day_of_week", "", `missing weekday before '#' in "#3"`},
		{ext, "0 0 * * 5#", ErrMissingPart, "day_of_week", "", `missing occurrence after '#' in "5#"`},
		{std, ", * * * *", ErrEmptyItem, "minute", ",", `minute field has no values: ","`},
		{std, "*-5 * * * *", ErrWildcardRangeStart, "minute", "*", `minute field: "*" cannot start a range: "*-5"`},
		{hash.WithHashKey("k"), "H(1 * * * *", ErrMalformed, "minute", "H(1", `invalid H expression syntax: "H(1"`},
		{hash.WithHashKey("k"), "H(1) * * * *", ErrMalformed, "minute", "H(1)", `invalid H range syntax: "H(1)"`},
		{ext, "0 0 Lx * *", ErrMalformed, "day_of_month", "Lx", `invalid L expression: "Lx"`},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			_, err := tt.p.Parse(tt.spec)
			errs := parseErrors(t, tt.p, tt.spec)
			e := errs[0]
			if e.Kind != tt.kind || e.Field != tt.field || e.Got != tt.got || e.Spec != tt.spec {
				t.Errorf("got kind %q, field %q, text %q, spec %q; want %q, %q, %q, %q",
					e.Kind, e.Field, e.Got, e.Spec, tt.kind, tt.field, tt.got, tt.spec)
			}
			if e.Err == nil || e.Err.Error() != tt.text {
				t.Errorf("Err = %v, want %s", e.Err, tt.text)
			}
			if len(errs) != 1 || err.Error() != tt.text {
				t.Errorf("got %d errors with text %q, want 1 with %q", len(errs), err, tt.text)
			}
			var one *ParseError
			if !errors.Is(err, tt.kind) || !errors.As(err, &one) || one != (*asList(t, err))[0] {
				t.Errorf("errors.Is(%q) = %v, errors.As gives %v", tt.kind, errors.Is(err, tt.kind), one)
			}
		})
	}
}

// asList returns the *ParseErrors in err.
func asList(t *testing.T, err error) *ParseErrors {
	t.Helper()
	var errs *ParseErrors
	if !errors.As(err, &errs) {
		t.Fatalf("%v is not a *ParseErrors", err)
	}
	return errs
}

func TestParseErrorSentinels(t *testing.T) {
	_, err := ParseStandard("")
	if !errors.Is(err, ErrEmpty) || !errors.Is(err, ErrEmptySpec) {
		t.Errorf("error for an empty spec matches ErrEmpty: %v, ErrEmptySpec: %v", errors.Is(err, ErrEmpty), errors.Is(err, ErrEmptySpec))
	}
	_, err = NewParser(hashOption).Parse("H * * * *")
	if !errors.Is(err, ErrHashKeyRequired) || !errors.Is(err, errHashKeyRequired) {
		t.Errorf("error for a missing hash key matches ErrHashKeyRequired: %v, errHashKeyRequired: %v",
			errors.Is(err, ErrHashKeyRequired), errors.Is(err, errHashKeyRequired))
	}
	_, err = ParseStandard("x * * * *")
	var num *strconv.NumError
	if !errors.As(err, &num) || num.Num != "x" {
		t.Errorf("errors.As(*strconv.NumError) = %v", num)
	}
	if errors.Is(err, ErrOutOfRange) {
		t.Error("an unknown value matches ErrOutOfRange")
	}
	_, again := ParseStandard("x * * * *")
	if err == again { //nolint:errorlint // comparing must not panic
		t.Error("two parses returned the same error value")
	}
	if got, want := ErrOutOfRange.Error(), "out_of_range"; got != want {
		t.Errorf("ErrOutOfRange.Error() = %q, want %q", got, want)
	}
}

func TestParseErrorLimits(t *testing.T) {
	const (
		maxInt = int(^uint(0) >> 1)
		second = time.Second
	)
	tests := []struct {
		p    Parser
		spec string
		want ParseError
	}{
		{NewParser(stdFields), "60 * * * *", ParseError{Min: 0, Max: 59}},
		{NewParser(stdFields), "0-70 * * * *", ParseError{Min: 0, Max: 59, Part: "end"}},
		{NewParser(stdFields), "70-5 * * * *", ParseError{Min: 0, Max: 59, Part: "start"}},
		{NewParser(stdFields), "*/90 * * * *", ParseError{Min: 1, Max: 59, Part: "step"}},
		{NewParser(stdFields), "*/0 * * * *", ParseError{Min: 1, Max: 59, Part: "step"}},
		{NewParser(stdFields), "1-5/9 * * * *", ParseError{Min: 1, Max: 4, Part: "step"}},
		{NewParser(stdFields), "59/2 * * * *", ParseError{Min: 1, Max: 1, Part: "step"}},
		{NewParser(stdFields | LenientSteps), "*/0 * * * *", ParseError{Min: 1, Max: maxInt, Part: "step"}},
		{NewParser(yearOption), "0 0 1 1 * 0-100", ParseError{Min: YearBase, Max: YearMax, Part: "start"}},
		{NewParser(extOption), "0 0 * * 9#1", ParseError{Min: 0, Max: 7, Part: "weekday"}},
		{NewParser(extOption), "0 0 * * 5#9", ParseError{Min: 1, Max: 5, Part: "occurrence"}},
		{NewParser(extOption), "0 0 L-31 * *", ParseError{Min: 1, Max: 30, Part: "offset"}},
		{NewParser(extOption), "0 0 32W * *", ParseError{Min: 1, Max: 31}},
		{NewParser(stdFields), "0 0 L * *", ParseError{Options: []string{"DomL"}}},
		{NewParser(stdFields), "0 0 LW * *", ParseError{Options: []string{"DomW"}}},
		{NewParser(stdFields), "0 0 * * 5#3", ParseError{Options: []string{"DowNth"}}},
		{NewParser(stdFields), "0 0 * * 5#L", ParseError{Options: []string{"DowLast"}}},
		{NewParser(stdFields), "H * * * *", ParseError{Options: []string{"Hash"}}},
		{NewParser(Minute), "@daily", ParseError{Options: []string{"Descriptor"}}},
		{NewParser(stdFields), "@every 10ms", ParseError{MinInterval: second}},
		{NewParser(stdFields), "* * * *", ParseError{Found: 4, Min: 5, Max: 5}},
		{NewParser(stdFields), "TZ=UTC", ParseError{Found: 0, Min: 5, Max: 5}},
		{NewParser(stdFields | Year | SecondOptional), "*", ParseError{Found: 1, Min: 6, Max: 7}},
		{NewParser(yearOption), "* * *", ParseError{Found: 3, Min: 5, Max: 6}},
		{NewParser(strictDays), "0 0 31 2 *", ParseError{Month: "2"}},
	}
	for _, tt := range tests {
		e := parseErrors(t, tt.p, tt.spec)[0]
		got := fmt.Sprint(e.Min, e.Max, e.Found, e.MinInterval, e.Part, e.Month, e.Options)
		w := tt.want
		if want := fmt.Sprint(w.Min, w.Max, w.Found, w.MinInterval, w.Part, w.Month, w.Options); got != want {
			t.Errorf("%q: limits %s, want %s", tt.spec, got, want)
		}
	}
}

// A parser that can't be valid reports its own error, not the spec's.
func TestParseErrorParserOptions(t *testing.T) {
	p := NewParser(Minute | Hour | DowOptional).WithSecondOptional()
	_, err := p.Parse("* * * * *")
	var errs *ParseErrors
	if err == nil || errors.As(err, &errs) {
		t.Errorf("error is %T (%v), want one about the parser", err, err)
	}
}

func TestParseErrorCacheCopy(t *testing.T) {
	p := NewParser(stdFields).WithCache()
	const spec = "* * L * *"
	first := parseErrors(t, p, spec)
	first[0].Got = "changed"
	first[0].Options[0] = "changed"
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := p.Parse(spec)
			errs := asList(t, err)
			(*errs)[0].Got = "changed"
			(*errs)[0].Options[0] = "changed"
			*errs = append(*errs, nil)
		})
	}
	wg.Wait()
	errs := parseErrors(t, p, spec)
	if len(errs) != 1 || errs[0].Got != "L" || !slices.Equal(errs[0].Options, []string{"DomL"}) {
		t.Errorf("cached errors changed: %d entries, first %+v", len(errs), errs[0])
	}
}
