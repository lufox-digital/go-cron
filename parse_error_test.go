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
		{std, "", ErrSpecEmpty, "", "", "empty spec string"},
		{std, strings.Repeat("*", 1024) + "/12345", ErrSpecTooLong, "", "/12345", "spec too long: 1030 > 1024"},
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
		{NewParser(stdFields | DowNth), "0 0 * * FRIL", ErrOptionRequired, "day_of_week", "FRIL", `dL syntax requires DowLast option: "FRIL"`},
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
		{ext, "0 0 * * 5#-1", ErrNegativeValue, "day_of_week", "-1", `invalid occurrence number in "5#-1": negative number (-1) not allowed: "-1"`},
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
		{hash.WithHashKey("k"), "H(1 * * * *", ErrExpressionMalformed, "minute", "H(1", `invalid H expression syntax: "H(1"`},
		{hash.WithHashKey("k"), "H(1) * * * *", ErrExpressionMalformed, "minute", "H(1)", `invalid H range syntax: "H(1)"`},
		{ext, "0 0 Lx * *", ErrExpressionMalformed, "day_of_month", "Lx", `invalid L expression: "Lx"`},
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
			if len(errs) != 1 {
				t.Errorf("got %d errors, want 1: %v", len(errs), errs)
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
	if !errors.Is(err, ErrSpecEmpty) || !errors.Is(err, ErrEmptySpec) {
		t.Errorf("error for an empty spec matches ErrSpecEmpty: %v, ErrEmptySpec: %v", errors.Is(err, ErrSpecEmpty), errors.Is(err, ErrEmptySpec))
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
		{NewParser(yearOption), "0 0 1 1 * 0-100", ParseError{Min: YearBase, Max: YearMax, Part: "start"}},
		{NewParser(extOption), "0 0 * * 9#1", ParseError{Min: 0, Max: 7, Part: "weekday"}},
		{NewParser(stdFields | LenientSteps), "*/0 * * * *", ParseError{Min: 1, Part: "step"}},
		{NewParser(extOption), "0 0 * * 5#9", ParseError{Min: 1, Max: 5, Part: "occurrence"}},
		{NewParser(extOption), "0 0 L-31 * *", ParseError{Min: 1, Max: 30, Part: "offset"}},
		{NewParser(extOption), "0 0 32W * *", ParseError{Min: 1, Max: 31}},
		{NewParser(stdFields), "0 0 L * *", ParseError{Options: []string{"DomL"}}},
		{NewParser(stdFields), "0 0 LW * *", ParseError{Options: []string{"DomW"}}},
		{NewParser(stdFields), "0 0 * * 5#3", ParseError{Options: []string{"DowNth"}}},
		{NewParser(stdFields), "0 0 * * 5#L", ParseError{Options: []string{"DowLast"}}},
		{NewParser(stdFields), "0 0 * * 5L", ParseError{Options: []string{"DowLast"}}},
		{NewParser(stdFields), "H * * * *", ParseError{Options: []string{"Hash"}}},
		{NewParser(Minute), "@daily", ParseError{Options: []string{"Descriptor"}}},
		{NewParser(stdFields), "@every 10ms", ParseError{MinInterval: time.Second}},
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

// allKinds lists every kind of parse error.
var allKinds = []ParseKindError{
	ErrSpecEmpty, ErrSpecTooLong, ErrFieldCount, ErrYearNotRecognized, ErrTimeZoneInvalid, ErrTimeZoneUnknown,
	ErrDescriptorUnknown, ErrDurationInvalid, ErrIntervalTooShort, ErrOptionRequired, ErrHashKeyRequired,
	ErrNeverOccurs, ErrOutOfRange, ErrReversedRange, ErrStepNotPositive, ErrStepTooLarge, ErrTooManyValues,
	ErrUnknownValue, ErrNegativeValue, ErrExtraSeparator, ErrMissingPart, ErrEmptyItem, ErrWildcardRangeStart,
	ErrExpressionMalformed,
}

// parseErrorList has specs and all of their errors, each as
// "kind@offset+length field part".
var parseErrorList = []struct {
	options ParseOption
	hashKey string
	spec    string
	want    string
}{
	// Every field and every item.
	{stdFields, "", "60 * 32 13 *", "out_of_range@0+2 minute; out_of_range@5+2 day_of_month; out_of_range@8+2 month"},
	{stdFields, "", "x 25 * * *", "unknown_value@0+1 minute; out_of_range@2+2 hour"},
	{stdFields, "", "61 61 * * *", "out_of_range@0+2 minute; out_of_range@3+2 hour"},
	{stdFields, "", "* * * * 8", "out_of_range@8+1 day_of_week"},
	{stdFields, "", "1,60,,61 * * * *", "out_of_range@2+2 minute; out_of_range@6+2 minute"},
	{stdFields, "", "* , * * *", "empty_item@2+1 hour"},
	{stdFields, "", "60 , 32 * *", "out_of_range@0+2 minute; empty_item@3+1 hour; out_of_range@5+2 day_of_month"},
	{stdFields, "", "é,60 * * * *", "unknown_value@0+2 minute; out_of_range@3+2 minute"},
	{stdFields, "", "TZ=UTC  60 * * * *", "out_of_range@8+2 minute"},
	{stdFields, "", "CRON_TZ=UTC 60 * * * * ", "out_of_range@12+2 minute"},
	{stdFields, "", "  60  25 * * *", "out_of_range@2+2 minute; out_of_range@6+2 hour"},
	{stdFields, "", "*\t25 * * *", "out_of_range@2+2 hour"},
	{stdFields | Second, "", "0 60 * * * 8,9", "out_of_range@2+2 minute; out_of_range@11+1 day_of_week; out_of_range@13+1 day_of_week"},
	{stdFields | SecondOptional, "", "60 * * * *", "out_of_range@0+2 minute"},
	{stdFields | SecondOptional, "", "60 60 * * * *", "out_of_range@0+2 second; out_of_range@3+2 minute"},

	// Every part of an item.
	{stdFields, "", "x/90 * * * *", "unknown_value@0+1 minute; step_too_large@2+2 minute step"},
	{stdFields, "", "0-70/90 * * * *", "out_of_range@2+2 minute end; step_too_large@5+2 minute step"},
	{stdFields, "", "70-80/0 * * * *", "out_of_range@0+2 minute start; out_of_range@3+2 minute end; step_not_positive@6+1 minute step"},
	{stdFields, "", "x-5 * * * *", "unknown_value@0+1 minute start"},
	{stdFields, "", "x-y/z * * * *", "unknown_value@0+1 minute start; unknown_value@2+1 minute end; unknown_value@4+1 minute step"},
	{stdFields, "", "60/5 * * * *", "out_of_range@0+2 minute"},
	{stdFields, "", "61-0/2 * * * *", "out_of_range@0+2 minute start"},
	{stdFields, "", "x-5/10 * * * *", "unknown_value@0+1 minute start"},
	{stdFields, "", "0-70/59 * * * *", "out_of_range@2+2 minute end"},
	{stdFields, "", "60/90 * * * *", "out_of_range@0+2 minute; step_too_large@3+2 minute step"},
	{stdFields, "", "-1 * * * *", "missing_part@0+0 minute start"},
	{stdFields, "", "1- * * * *", "missing_part@2+0 minute end"},
	{stdFields, "", "- * * * *", "missing_part@0+0 minute start; missing_part@1+0 minute end"},
	{stdFields, "", "*/ * * * *", "missing_part@2+0 minute step"},
	{stdFields, "", "*/-5 * * * *", "negative_value@2+2 minute step"},
	{stdFields, "", "*-70/90 * * * *", "wildcard_range_start@0+1 minute; out_of_range@2+2 minute end; step_too_large@5+2 minute step"},
	{stdFields, "", "1-2-3/90 * * * *", "extra_separator@0+5 minute; step_too_large@6+2 minute step"},
	{stdFields, "", "x-2-3 * * * *", "extra_separator@0+5 minute; unknown_value@0+1 minute start"},
	{stdFields, "", "60/2/3 * * * *", "extra_separator@0+6 minute; out_of_range@0+2 minute"},
	{stdFields, "", "* * * foo-13 *", "unknown_value@6+3 month start; out_of_range@10+2 month end"},
	{stdFields, "", "99999999999999999999 * * * *", "out_of_range@0+20 minute"},
	{stdFields, "", "-99999999999999999999/5 * * * *", "missing_part@0+0 minute start; out_of_range@1+20 minute end"},
	{stdFields, "", "*/99999999999999999999 * * * *", "step_too_large@2+20 minute step"},
	{stdFields, "", "*/-99999999999999999999 * * * *", "negative_value@2+21 minute step"},

	// The year.
	{yearOption, "", "0 0 1 1 * 2020-x", "unknown_value@15+1 year end"},
	{yearOption, "", "0 0 1 1 * 1-100000,1,x", "too_many_values@10+12 year; unknown_value@21+1 year"},
	{yearOption, "", "0 0 1 1 * 1-200000,0,1-300000", "too_many_values@10+8 year; out_of_range@19+1 year; too_many_values@21+8 year"},
	{yearOption, "", "0 0 1 1 * 0-2147483648/0", "out_of_range@10+1 year start; out_of_range@12+10 year end; step_not_positive@23+1 year step"},
	{yearOption, "", "0 0 1 1 * 3000000000", "out_of_range@10+10 year"},
	{yearOption, "", "0 0 1 1 * 2030-2020/x", "reversed_range@10+11 year; unknown_value@20+1 year step"},
	{yearOption, "", "60 0 1 1 * 0", "out_of_range@0+2 minute; year_not_recognized@11+1 year"},
	{yearOption, "", "60 0 1 1 * 99999999999999999999", "out_of_range@0+2 minute; out_of_range@11+20 year"},
	{stdFields | Year, "", "60 0 1 1 * 99999999999999999999,2020", "out_of_range@0+2 minute; out_of_range@11+20 year"},

	// The number of fields.
	{stdFields, "", "0 30 14 * * *", "field_count@12+1 6 of 5-5; out_of_range@2+2 hour"},
	{stdFields, "", "60 0 * *", "field_count@8+0 4 of 5-5; out_of_range@0+2 minute"},
	{stdFields, "", "* * * * * 60 61 ", "field_count@10+5 7 of 5-5"},
	{stdFields, "", "TZ=UTC 60", "field_count@9+0 1 of 5-5; out_of_range@7+2 minute"},
	{stdFields, "", "TZ=UTC", "field_count@6+0 0 of 5-5"},
	{stdFields, "", "TZ=UTC  ", "field_count@8+0 0 of 5-5"},
	{stdFields, "", "   ", "field_count@3+0 0 of 5-5"},
	{stdFields | SecondOptional, "", "60 0 * *", "field_count@8+0 4 of 5-6; out_of_range@0+2 minute"},
	{stdFields | SecondOptional, "", "0 60 0 * * * *", "field_count@13+1 7 of 5-6; out_of_range@2+2 minute"},
	{stdFields | Second, "", "60 60 25", "field_count@8+0 3 of 6-6; out_of_range@0+2 second; out_of_range@3+2 minute; out_of_range@6+2 hour"},
	{yearOption, "", "60 * * * * * 0", "field_count@13+1 7 of 5-6; out_of_range@0+2 minute"},
	{strictDays, "", "0 0 31 2", "field_count@8+0 4 of 5-5"},
	{Descriptor, "", "60 * * * *", "field_count@0+10 5 of 0-0"},

	// A spec that can't be read at all.
	{stdFields, "", "", "spec_empty@-1+0"},
	{stdFields, "", strings.Repeat("*", 1024) + " 1234", "spec_too_long@1024+5"},
	{stdFields, "", `TZ="a!b" * * * * *`, "time_zone_invalid@4+3"},
	{stdFields, "", "TZ= * * * * *", "time_zone_invalid@3+0"},
	{stdFields, "", "TZ=T 60 * * * *", "time_zone_unknown@3+1"},
	{stdFields, "", "CRON_TZ='Foo/Bar' 60 * * * *", "time_zone_unknown@9+7"},
	{stdFields, "", "TZ=UTC @every 10ms", "interval_too_short@14+4"},
	{stdFields, "", "@every_aligned 5 minutes", "duration_invalid@15+9"},
	{stdFields, "", "TZ=UTC @dayly", "descriptor_unknown@7+6"},
	{Minute, "", "TZ=UTC @daily", "option_required@7+6 Descriptor"},

	// Options and hash keys.
	{stdFields, "", "H 25 * * *", "option_required@0+1 minute Hash; out_of_range@2+2 hour"},
	{stdFields, "", "1,H/5,60 * * * *", "option_required@2+3 minute Hash; out_of_range@6+2 minute"},
	{hashOption, "", "H H 32 * *", "hash_key_required@0+1 minute; out_of_range@4+2 day_of_month"},
	{hashOption, "", "0 1,H(0-24) * * *", "hash_key_required@4+7 hour; out_of_range@8+2 hour end"},
	{strictDays | Hash, "", "0 0 H(30-31) 2 *", "hash_key_required@4+8 day_of_month"},
	{stdFields, "", "0 0 70,L * *", "out_of_range@4+2 day_of_month; option_required@7+1 day_of_month DomL"},
	{stdFields, "", "0 0 LW,L-3 * *", "option_required@4+2 day_of_month DomW; option_required@7+3 day_of_month DomL"},
	{stdFields, "", "0 0 * * 9,5#3,5#L", "out_of_range@8+1 day_of_week; option_required@10+3 day_of_week DowNth; option_required@14+3 day_of_week DowLast"},
	{stdFields | DowNth, "", "0 0 * * x#L", "unknown_value@8+1 day_of_week weekday; option_required@8+3 day_of_week DowLast"},
	{stdFields, "", "0 0 * * 9,5L,fril", "out_of_range@8+1 day_of_week; option_required@10+2 day_of_week DowLast; option_required@13+4 day_of_week DowLast"},
	{stdFields | DowLast, "", "0 0 * * 9L,MON-FRIL,2-6L,5L/2,5L-3W,L,xL", "out_of_range@8+1 day_of_week weekday; unknown_value@15+4 day_of_week end; unknown_value@22+2 day_of_week end; unknown_value@25+2 day_of_week; unknown_value@30+2 day_of_week start; unknown_value@33+2 day_of_week end; unknown_value@36+1 day_of_week; unknown_value@38+2 day_of_week"},

	{stdFields, "", "0 0 l-3,32W,15w * *", "option_required@4+3 day_of_month DomL; option_required@8+3 day_of_month DomW; option_required@12+3 day_of_month DomW"},
	{stdFields, "", "H(1-5)/2 * * * *", "option_required@0+8 minute Hash"},

	// Text that no option accepts is a wrong value.
	{stdFields, "", "0 0 JUL,hello,1L * *", "unknown_value@4+3 day_of_month; unknown_value@8+5 day_of_month; unknown_value@14+2 day_of_month"},
	{stdFields, "", "0 0 WED,Lx,xW,L-x * *", "unknown_value@4+3 day_of_month; unknown_value@8+2 day_of_month; unknown_value@11+2 day_of_month; unknown_value@14+1 day_of_month start; unknown_value@16+1 day_of_month end"},
	{extOption, "", "0 0 WED,1W5 * *", "unknown_value@4+3 day_of_month; unknown_value@8+3 day_of_month"},
	{stdFields | DomL, "", "0 0 WED,xW,15W * *", "unknown_value@4+3 day_of_month; unknown_value@8+2 day_of_month; option_required@11+3 day_of_month DomW"},
	{stdFields, "", "Hello,H(1,H5 * * * *", "unknown_value@0+5 minute; unknown_value@6+3 minute; unknown_value@10+2 minute"},
	{stdFields, "", "0 0 HW * H#3", "unknown_value@4+2 day_of_month; unknown_value@9+1 day_of_week weekday; option_required@9+3 day_of_week DowNth"},
	{stdFields, "", "0 0 * * 5#x,5#", "unknown_value@10+1 day_of_week occurrence; missing_part@14+0 day_of_week occurrence"},
	{stdFields | DowLast, "", "0 0 * * 5#x", "unknown_value@10+1 day_of_week occurrence"},
	{hashOption, "", "Hello * * * *", "expression_malformed@0+5 minute"},
	{hashOption, "", "Hello H/x * * *", "expression_malformed@0+5 minute; hash_key_required@6+3 hour; unknown_value@8+1 hour step"},

	// Extended syntax and H.
	{extOption, "", "0 0 70,L-40,x * *", "out_of_range@4+2 day_of_month; out_of_range@9+2 day_of_month offset; unknown_value@12+1 day_of_month"},
	{extOption, "", "0 0 * * x#9", "unknown_value@8+1 day_of_week weekday; out_of_range@10+1 day_of_week occurrence"},
	{extOption, "", "0 0 * * #", "missing_part@8+0 day_of_week weekday; missing_part@9+0 day_of_week occurrence"},
	{extOption, "", "0 0 fooW * *", "unknown_value@4+3 day_of_month"},
	{extOption, "", "0 0 W,Lx,40w * *", "missing_part@4+0 day_of_month; expression_malformed@6+2 day_of_month; out_of_range@9+2 day_of_month"},
	{hashOption, "k", "H(x-70)/0 * * * *", "unknown_value@2+1 minute start; out_of_range@4+2 minute end; step_not_positive@8+1 minute step"},
	{hashOption, "k", "H(70-5) * * * *", "out_of_range@2+2 minute start"},
	{hashOption, "k", "H(1-5/2) * * * *", "expression_malformed@0+8 minute"},
	{hashOption, "k", "H/2/3,H/x * * * *", "extra_separator@0+5 minute; unknown_value@8+1 minute step"},

	// Days that never occur.
	{strictDays, "", "0 0 31 2 *", "never_occurs@4+2 day_of_month"},
	{strictDays | Hash, "", "0 H 31 2 *", "hash_key_required@2+1 hour; never_occurs@4+2 day_of_month"},
	{strictDays, "", "60 0 31 2 *", "out_of_range@0+2 minute; never_occurs@5+2 day_of_month"},
	{strictDays, "", "0 0 31 2 9", "out_of_range@9+1 day_of_week"},
}

// listed returns errs as parseErrorList has them.
func listed(errs ParseErrors) string {
	list := make([]string, len(errs))
	for i, e := range errs {
		words := []string{fmt.Sprintf("%s@%d+%d", e.Kind, e.Offset, e.Len)}
		if e.Kind == ErrFieldCount {
			words = append(words, fmt.Sprintf("%d of %d-%d", e.Found, e.Min, e.Max))
		}
		for _, word := range append([]string{e.Field, e.Part}, e.Options...) {
			if word != "" {
				words = append(words, word)
			}
		}
		list[i] = strings.Join(words, " ")
	}
	return strings.Join(list, "; ")
}

func TestParseErrorList(t *testing.T) {
	for _, tt := range parseErrorList {
		p := NewParser(tt.options).WithHashKey(tt.hashKey)
		if got := listed(parseErrors(t, p, tt.spec)); got != tt.want {
			t.Errorf("%q:\n got %s\nwant %s", tt.spec, got, tt.want)
		}
		_, err := p.Parse(tt.spec)
		checkParseError(t, tt.spec, err)
	}
}

// The limits of an error that today's values don't reach.
func TestParseErrorListLimits(t *testing.T) {
	tests := []struct {
		spec      string
		min, max  int
		got, part string
	}{
		{"99999999999999999999 * * * *", 0, 59, "99999999999999999999", ""},
		{"*/99999999999999999999 * * * *", 1, 59, "99999999999999999999", "step"},
		{"5-70/90 * * * *", 1, 59, "90", "step"},
		{"x-5/90 * * * *", 1, 59, "90", "step"},
	}
	for _, tt := range tests {
		errs := parseErrors(t, NewParser(stdFields), tt.spec)
		e := errs[len(errs)-1]
		if e.Min != tt.min || e.Max != tt.max || e.Got != tt.got || e.Part != tt.part {
			t.Errorf("%q: %q %s %d to %d, want %q %s %d to %d", tt.spec, e.Got, e.Part, e.Min, e.Max, tt.got, tt.part, tt.min, tt.max)
		}
	}
}

// A spec with an error must not run the loops that expand a range.
func TestParseErrorNoExpansion(t *testing.T) {
	for _, spec := range []string{"0-9000000000 * * * *", "0-9000000000/2 * * * *", "0 0 1 1 * 0-2147483647"} {
		start := time.Now()
		parseErrors(t, NewParser(yearOption), spec)
		if took := time.Since(start); took > 100*time.Millisecond {
			t.Errorf("%q took %v", spec, took)
		}
	}
}

// An error that is not a parse error still rejects the spec.
func TestAppendErrorsPlain(t *testing.T) {
	plain := errors.New("plain")
	list := appendErrors(nil, plain, 3)
	if len(list) != 1 || list[0].Kind != ErrExpressionMalformed || !errors.Is(list[0], plain) || list[0].Offset != 3 {
		t.Errorf("appendErrors gives %+v", list)
	}
}

func TestOffsets(t *testing.T) {
	tests := []struct {
		s     string
		parts []string
		want  []int
	}{
		{"", nil, []int{}},
		{" * *\t* ", []string{"*", "*", "*"}, []int{1, 3, 5}},
		{"1,,11,1", []string{"1", "11", "1"}, []int{0, 3, 6}},
	}
	for _, tt := range tests {
		if got := offsets(tt.s, tt.parts); !slices.Equal(got, tt.want) {
			t.Errorf("offsets(%q, %q) = %v, want %v", tt.s, tt.parts, got, tt.want)
		}
	}
}

func TestParseErrorText(t *testing.T) {
	const optionalSecondAndYear = stdFields | SecondOptional | YearOptional
	tests := []struct {
		options       ParseOption
		hashKey, spec string
		want          string
	}{
		{stdFields, "", "60 * 32 13 *", `"60 * 32 13 *": minute: 60 is out of range, valid values are 0 through 59 (and 2 more)`},
		{stdFields, "", "0 30 14 * * *", `"0 30 14 * * *": found 6 fields, expected 5 (and 1 more)`},
		{stdFields, "", "*", `"*": found 1 field, expected 5`},
		{stdFields, "", "TZ=UTC", `"TZ=UTC": found 0 fields, expected 5`},
		{stdFields | SecondOptional, "", "* * * *", `"* * * *": found 4 fields, expected 5 or 6`},
		{optionalSecondAndYear, "", "* * * *", `"* * * *": found 4 fields, expected 5 through 7`},
		{stdFields, "", "", `"": the spec is empty`},
		{stdFields, "", strings.Repeat("*", 1030), `the spec is 1030 bytes long, the limit is 1024: the excess starts "******"`},
		{stdFields, "", strings.Repeat("*", 2000), `the spec is 2000 bytes long, the limit is 1024: the excess starts "********************"`},
		{yearOption, "", "0 0 1 1 * 0", `"0 0 1 1 * 0": year: "0" is not a year, expected 100 or more`},
		{stdFields, "", "TZ=a!b * * * * *", `"TZ=a!b * * * * *": time zone "a!b": invalid character '!' at position 1 in timezone`},
		{stdFields, "", "TZ= * * * * *", `"TZ= * * * * *": time zone "": empty timezone string`},
		{stdFields, "", "TZ=Foo/Bar * * * * *", `"TZ=Foo/Bar * * * * *": unknown time zone "Foo/Bar"`},
		{stdFields, "", "@dayly", `"@dayly": unknown descriptor "@dayly", did you mean "@daily"?`},
		{stdFields, "", "@every 5 minutes", `"@every 5 minutes": "5 minutes" is not a duration such as 1h30m, did you mean "5m"?`},
		{stdFields, "", "@every 10ms", `"@every 10ms": 10ms is shorter than the minimum, 1s`},
		{stdFields, "", "0 0 L * *", `"0 0 L * *": day of the month: "L" needs the parse option DomL`},
		{stdFields, "", "H * * * *", `"H * * * *": minute: "H" needs the parse option Hash`},
		{hashOption, "", "H * * * *", `"H * * * *": minute: "H" needs a hash key: use ParseWithHashKey or WithHashKey`},
		{strictDays, "", "0 0 31 2 *", `"0 0 31 2 *": day of the month: "31" matches no day when the month is "2"`},
		{strictDays, "", "0 0 30,31 FEB *", `"0 0 30,31 FEB *": day of the month: "30,31" matches no day when the month is "FEB"`},
		{hashOption, "k", "H/99999999999999999999 * * * *", `"H/99999999999999999999 * * * *": minute: step 99999999999999999999 is too large`},
		{stdFields | LenientSteps, "", "*/99999999999999999999 * * * *", `"*/99999999999999999999 * * * *": minute: step 99999999999999999999 is too large`},
		{Descriptor, "", "60 * * * *", `"60 * * * *": the parser accepts only descriptors such as @daily`},
		{Descriptor, "", "TZ=UTC", `"TZ=UTC": the parser accepts only descriptors such as @daily`},
		{yearOption, "", "0 0 1 1 * 99999999999999999999", `"0 0 1 1 * 99999999999999999999": year: 99999999999999999999 is out of range, valid values are 100 through 2147483647`},
		{stdFields, "", "* * * * 8", `"* * * * 8": day of the week: 8 is out of range, valid values are 0 through 7 or SUN through SAT`},
		{Descriptor, "", "* * * * *", `"* * * * *": the parser accepts only descriptors such as @daily`},
		{hashOption, "k", "0 0 * * H(0-8)", `"0 0 * * H(0-8)": day of the week: 8 is out of range, valid values are 0 through 7`},
		{stdFields, "", "0 0 * * 99999999999999999999", `"0 0 * * 99999999999999999999": day of the week: 99999999999999999999 is out of range, valid values are 0 through 7 or SUN through SAT`},
		{extOption, "", "0 0 * * 8#1", `"0 0 * * 8#1": day of the week: 8 is out of range, valid values are 0 through 7 or SUN through SAT`},
		{extOption, "", "0 0 * * 5#6", `"0 0 * * 5#6": day of the week: 6 is out of range, valid values are 1 through 5`},
		{yearOption, "", "0 0 1 1 * 2030-2020", `"0 0 1 1 * 2030-2020": year: 2030-2020 ends before it starts`},
		{yearOption, "", "0 0 1 1 * 2030-2020/x", `"0 0 1 1 * 2030-2020/x": year: 2030-2020 ends before it starts (and 1 more)`},
		{stdFields, "", "*/0 * * * *", `"*/0 * * * *": minute: step 0 is too small, the minimum is 1`},
		{stdFields, "", "*/90 * * * *", `"*/90 * * * *": minute: step 90 is too large, the maximum is 59`},
		{yearOption, "", "0 0 1 1 * 1-200000", `"0 0 1 1 * 1-200000": year: selects more than 100000 years`},
		{stdFields, "", "x * * * *", `"x * * * *": minute: "x" is not a number`},
		{stdFields, "", "* * * x *", `"* * * x *": month: "x" is not a number or a name`},
		{stdFields, "", "* * * */x *", `"* * * */x *": month: "x" is not a number`},
		{extOption, "", "0 0 * * x#1", `"0 0 * * x#1": day of the week: "x" is not a number or a name`},
		{hashOption, "k", "0 0 * * H(MON-5)", `"0 0 * * H(MON-5)": day of the week: "MON" is not a number`},
		{extOption, "", "0 0 * * 5#-1", `"0 0 * * 5#-1": day of the week: -1 is negative`},
		{stdFields, "", "1-2-3 * * * *", `"1-2-3 * * * *": minute: "1-2-3" has too many hyphens`},
		{stdFields, "", "1/2/3 * * * *", `"1/2/3 * * * *": minute: "1/2/3" has too many slashes`},
		{stdFields, "", "1-2-3/4/5 * * * *", `"1-2-3/4/5 * * * *": minute: "1-2-3/4/5" has too many slashes (and 1 more)`},
		{stdFields, "", "-1 * * * *", `"-1 * * * *": minute: the range has no start`},
		{stdFields, "", "1- * * * *", `"1- * * * *": minute: the range has no end`},
		{stdFields, "", "*/ * * * *", `"*/ * * * *": minute: the step is missing`},
		{extOption, "", "0 0 * * 5#", `"0 0 * * 5#": day of the week: the occurrence after # is missing`},
		{extOption, "", "0 0 * * #3", `"0 0 * * #3": day of the week: the weekday before # is missing`},
		{extOption, "", "0 0 L- * *", `"0 0 L- * *": day of the month: the offset is missing`},
		{extOption, "", "0 0 W * *", `"0 0 W * *": day of the month: the value is missing`},
		{stdFields, "", ", * * * *", `", * * * *": minute: "," has no values`},
		{stdFields, "", "*-5 * * * *", `"*-5 * * * *": minute: "*" cannot start a range`},
		{hashOption, "k", "H(1 * * * *", `"H(1 * * * *": minute: "H(1" is not a valid H expression`},
		{extOption, "", "0 0 Lx * *", `"0 0 Lx * *": day of the month: "Lx" is not a valid L expression`},
		{stdFields, "", "\x1b * * * *", `"\x1b * * * *": minute: "\x1b" is not a number`},
		{stdFields, "", "99999999999999999999\x1b * * * *", `"99999999999999999999\x1b * * * *": minute: "99999999999999999999\x1b" is not a number`},
		{stdFields, "", "*/99999999999999999999+ * * * *", `"*/99999999999999999999+ * * * *": minute: "99999999999999999999+" is not a number`},
		{stdFields, "", "*/-99999999999999999999\x1b * * * *", `"*/-99999999999999999999\x1b * * * *": minute: "-99999999999999999999\x1b" is not a number`},
	}
	for _, tt := range tests {
		_, err := NewParser(tt.options).WithHashKey(tt.hashKey).Parse(tt.spec)
		if err == nil || err.Error() != tt.want {
			t.Errorf("%.40q:\n got %v\nwant %s", tt.spec, err, tt.want)
		}
	}

	errs := parseErrors(t, NewParser(stdFields), "60 * 32 13 *")
	if got, want := errs[1].Error(), `"60 * 32 13 *": day of the month: 32 is out of range, valid values are 1 through 31`; got != want {
		t.Errorf("second error:\n got %s\nwant %s", got, want)
	}
}

// TestParseErrorTooLongCut checks that the excess quoted in the error for a
// spec that is too long starts and ends at whole characters.
func TestParseErrorTooLongCut(t *testing.T) {
	stars := strings.Repeat("*", MaxSpecLength-1)
	tests := []struct{ spec, want string }{
		{stars + "é * *", `the excess starts " * *"`},                                            // the limit cuts é
		{stars + "*" + strings.Repeat("x", 19) + "😀", `the excess starts "xxxxxxxxxxxxxxxxxxx"`}, // 20 bytes cut 😀
	}
	for _, tt := range tests {
		_, err := ParseStandard(tt.spec)
		if err == nil || !strings.HasSuffix(err.Error(), tt.want) {
			t.Errorf("%.20q…: got %v, want …%s", tt.spec[len(stars):], err, tt.want)
		}
	}
}

// TestParseErrorTextZeroParser checks that a zero Parser, which has no fields
// and no Descriptor, doesn't say that it accepts descriptors.
func TestParseErrorTextZeroParser(t *testing.T) {
	tests := []struct{ spec, want string }{
		{"* * * * *", `"* * * * *": the parser has no fields, and a descriptor such as @daily needs the parse option Descriptor`},
		{"@daily", `"@daily": "@daily" needs the parse option Descriptor`},
	}
	for _, tt := range tests {
		if _, err := (Parser{}).Parse(tt.spec); err == nil || err.Error() != tt.want {
			t.Errorf("%q:\n got %v\nwant %s", tt.spec, err, tt.want)
		}
	}
}

// Errors that Parse doesn't return still have a text.
func TestParseErrorTextFallback(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{&ParseErrors{}, "no errors"},
		{&ParseError{Spec: "x", Kind: "new"}, `"x": new`},
		{&ParseError{Spec: "x", Kind: "new", Err: errors.New("plain")}, `"x": plain`},
		{&ParseError{Spec: "x", Kind: "new", Err: errors.Join(errors.New("a"), errors.New("b"))}, `"x": a; b`},
		{&ParseError{Spec: "x", Kind: "new", Err: errors.New("a\r\nb\rc")}, `"x": a; b; c`},
		{&ParseErrors{{Spec: "x", Kind: "new", Err: errors.Join(errors.New("a"), errors.New("b"))}}, `"x": a; b`},
		{&ParseError{Spec: "x", Kind: ErrExpressionMalformed, Err: errors.New("plain")}, `"x": plain`},
		{&ParseError{Spec: "x", Kind: ErrTimeZoneInvalid, Got: "y"}, `"x": time zone "y" is not valid`},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("got %s, want %s", got, tt.want)
		}
	}
}

// specParser is a ScheduleParser with errors of its own.
type specParser struct{}

func (specParser) Parse(string) (Schedule, error) { return nil, errors.New("no") }

// otherSpecParser is a ScheduleParser whose errors are about another spec.
type otherSpecParser struct{}

func (otherSpecParser) Parse(string) (Schedule, error) {
	return nil, &ParseErrors{{Kind: ErrSpecEmpty, Spec: "y"}}
}

func TestParseErrorCallers(t *testing.T) {
	_, err := ParseUnion(NewParser(stdFields), "* * * * *", "61 * * * *")
	if want := `cron: union spec 1: "61 * * * *": minute: 61 is out of range, valid values are 0 through 59`; err == nil || err.Error() != want {
		t.Errorf("ParseUnion:\n got %v\nwant %s", err, want)
	}
	_, err = ParseUnion(specParser{}, "x")
	if want := `cron: union spec 0 "x": no`; err == nil || err.Error() != want {
		t.Errorf("ParseUnion with a custom parser:\n got %v\nwant %s", err, want)
	}

	_, err = ParseUnion(otherSpecParser{}, "x")
	if want := `cron: union spec 0 "x": "y": the spec is empty`; err == nil || err.Error() != want {
		t.Errorf("ParseUnion with another spec's error:\n got %v\nwant %s", err, want)
	}

	// A cached spec's zone can stop loading.
	p := NewParser(stdFields).WithCache()
	const gone = "TZ=Gone/Zone 0 0 * * *"
	p.cache.Store(p.cacheKey(gone), cacheEntry{schedule: &SpecSchedule{}})
	_, err = p.DescribeSpec(gone)
	if want := `"TZ=Gone/Zone 0 0 * * *": unknown time zone "Gone/Zone"`; err == nil || err.Error() != want {
		t.Errorf("DescribeSpec:\n got %v\nwant %s", err, want)
	}

	err = AnalyzeSpec("").Error
	var errs *ParseErrors
	if !errors.Is(err, ErrEmptySpec) || !errors.Is(err, ErrSpecEmpty) || !errors.As(err, &errs) {
		t.Errorf("AnalyzeSpec(\"\") error is %T (%v), want *ParseErrors that matches ErrEmptySpec", err, err)
	}
}
