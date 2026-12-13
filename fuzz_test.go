// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
)

// FuzzParseStandard tests the standard 5-field parser against arbitrary input.
// It verifies that the parser handles malformed input gracefully without panicking.
func FuzzParseStandard(f *testing.F) {
	// Seed corpus with valid expressions
	f.Add("* * * * *")
	f.Add("0 0 1 1 *")
	f.Add("*/5 * * * *")
	f.Add("0 0 * * MON-FRI")
	f.Add("0 9-17 * * *")
	f.Add("0,30 * * * *")
	f.Add("0 0 1,15 * *")

	// Predefined schedules
	f.Add("@yearly")
	f.Add("@monthly")
	f.Add("@weekly")
	f.Add("@daily")
	f.Add("@hourly")
	f.Add("@annually")
	f.Add("@midnight")

	// Interval schedules
	f.Add("@every 1h")
	f.Add("@every 30m")
	f.Add("@every 1h30m")
	f.Add("@every 5s")

	// Timezone prefixes
	f.Add("TZ=UTC * * * * *")
	f.Add("TZ=America/New_York 0 9 * * *")
	f.Add("CRON_TZ=Europe/London 0 0 * * *")

	// Edge cases
	f.Add("59 23 31 12 6")
	f.Add("0 0 1 1 0")
	f.Add("0-59 0-23 1-31 1-12 0-6")
	f.Add("*/1 */1 */1 */1 */1")

	// Invalid inputs that should not panic
	f.Add("")
	f.Add("    ")
	f.Add("invalid")
	f.Add("* * *")
	f.Add("60 * * * *")
	f.Add("-1 * * * *")
	f.Add("* 25 * * *")
	f.Add("* * 32 * *")
	f.Add("* * * 13 *")
	f.Add("* * * * 8")
	f.Add("*/0 * * * *")
	f.Add("5-3 * * * *")
	f.Add("0 *-5 * * *")
	f.Add("*-/2 * * * *")
	f.Add("* , * * *")
	f.Add("1,,5 * * * *")
	f.Add("TZ= * * * * *")
	f.Add("TZ=Invalid/Zone * * * * *")

	f.Fuzz(func(t *testing.T, spec string) {
		// Should not panic regardless of input
		_, err := ParseStandard(spec)
		checkParseError(t, spec, err)
	})
}

// FuzzParseWithSeconds tests the 6-field parser (with seconds) against arbitrary input.
func FuzzParseWithSeconds(f *testing.F) {
	// Seed corpus with valid 6-field expressions
	f.Add("0 * * * * *")
	f.Add("*/10 * * * * *")
	f.Add("0 0 0 1 1 *")
	f.Add("30 30 12 * * MON")
	f.Add("0-59 0-59 0-23 1-31 1-12 0-6")

	// Edge cases
	f.Add("59 59 23 31 12 6")
	f.Add("0 0 0 1 1 0")

	// Invalid inputs
	f.Add("")
	f.Add("* * * * *") // Missing seconds field for WithSeconds parser
	f.Add("60 * * * * *")
	f.Add("-1 * * * * *")

	parser := NewParser(Second | Minute | Hour | Dom | Month | Dow | Descriptor)

	f.Fuzz(func(t *testing.T, spec string) {
		// Should not panic regardless of input
		_, err := parser.Parse(spec)
		checkParseError(t, spec, err)
	})
}

// FuzzParseOptionalSeconds tests the parser with optional seconds field.
func FuzzParseOptionalSeconds(f *testing.F) {
	// 5-field expressions (no seconds)
	f.Add("* * * * *")
	f.Add("0 0 * * *")

	// 6-field expressions (with seconds)
	f.Add("0 * * * * *")
	f.Add("*/5 0 * * * *")

	// Mixed edge cases
	f.Add("")
	f.Add("invalid")
	f.Add("* * *")
	f.Add("* * * * * * *") // Too many fields

	parser := NewParser(SecondOptional | Minute | Hour | Dom | Month | Dow | Descriptor)

	f.Fuzz(func(t *testing.T, spec string) {
		// Should not panic regardless of input
		_, err := parser.Parse(spec)
		checkParseError(t, spec, err)
	})
}

// FuzzScheduleNext tests the schedule's Next() calculation against arbitrary times.
// This ensures the schedule calculation doesn't panic on edge case times.
func FuzzScheduleNext(f *testing.F) {
	// Various timestamps
	f.Add(int64(0))            // Unix epoch
	f.Add(int64(1609459200))   // 2021-01-01 00:00:00 UTC
	f.Add(int64(1735689600))   // 2025-01-01 00:00:00 UTC
	f.Add(int64(4102444800))   // 2100-01-01 00:00:00 UTC
	f.Add(int64(-62135596800)) // 0001-01-01 00:00:00 UTC
	f.Add(int64(253402300799)) // 9999-12-31 23:59:59 UTC
	f.Add(int64(1615705200))   // 2021-03-14 03:00:00 UTC (DST transition)
	f.Add(int64(1636268400))   // 2021-11-07 02:00:00 UTC (DST transition)
	f.Add(time.Now().Unix())   // Current time
	f.Add(time.Now().Add(time.Hour).Unix())

	// Create a simple schedule for testing
	schedule, err := ParseStandard("*/5 * * * *")
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, timestamp int64) {
		// Bound the timestamp to reasonable values to avoid overflow
		if timestamp < -62135596800 || timestamp > 253402300799 {
			return
		}
		tm := time.Unix(timestamp, 0).UTC()
		// Should not panic regardless of input time
		_ = schedule.Next(tm)
	})
}

// FuzzConstantDelaySchedule tests the ConstantDelaySchedule against arbitrary times and durations.
func FuzzConstantDelaySchedule(f *testing.F) {
	f.Add(int64(0), int64(1000000000))             // 1 second
	f.Add(int64(1609459200), int64(60000000000))   // 1 minute
	f.Add(int64(1735689600), int64(3600000000000)) // 1 hour

	f.Fuzz(func(t *testing.T, timestamp int64, delayNanos int64) {
		// Bound inputs
		if timestamp < -62135596800 || timestamp > 253402300799 {
			return
		}
		if delayNanos < 1000000000 { // Minimum 1 second
			delayNanos = 1000000000
		}
		if delayNanos > 86400000000000 { // Maximum 1 day
			delayNanos = 86400000000000
		}

		tm := time.Unix(timestamp, 0).UTC()
		schedule := ConstantDelaySchedule{Delay: time.Duration(delayNanos)}
		// Should not panic
		_ = schedule.Next(tm)
	})
}

// checkParseError checks that a non-nil err from Parse is a list of errors
// that point at their own text in spec, in order.
func checkParseError(t *testing.T, spec string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	var errs *ParseErrors
	if !errors.As(err, &errs) || len(*errs) == 0 {
		t.Fatalf("Parse(%q) error is %T with no errors: %v", spec, err, err)
	}
	last := -1
	for i, e := range *errs {
		if !slices.Contains(allKinds, e.Kind) || e.Err == nil || e.Spec != spec {
			t.Errorf("Parse(%q) error %d: kind %q, cause %v, spec %q", spec, i, e.Kind, e.Err, e.Spec)
		}
		if e.Field != "" && e.Field != fieldYear && !slices.Contains(fieldNames, e.Field) {
			t.Errorf("Parse(%q) error %d: field %q", spec, i, e.Field)
		}
		if e.Offset == -1 {
			if e.Kind != ErrSpecEmpty {
				t.Errorf("Parse(%q) error %d: %s has no position", spec, i, e.Kind)
			}
			continue
		}
		if e.Offset < 0 || e.Offset+e.Len > len(spec) || spec[e.Offset:e.Offset+e.Len] != e.Got {
			t.Errorf("Parse(%q) error %d: %s at %d+%d is not %q", spec, i, e.Kind, e.Offset, e.Len, e.Got)
		}
		if e.Kind == ErrFieldCount && i == 0 {
			continue
		}
		if e.Offset < last || e.Kind == ErrFieldCount {
			t.Errorf("Parse(%q) error %d: %s at %d is out of order", spec, i, e.Kind, e.Offset)
		}
		last = e.Offset
	}
}

// checkSuggestions checks that each suggestion in err, the error from p for
// spec, removes the error it is for, and that Detail prints on any terminal.
func checkSuggestions(t *testing.T, p Parser, spec string, err error) {
	t.Helper()
	var errs *ParseErrors
	if !errors.As(err, &errs) {
		return
	}
	for _, e := range *errs {
		if e.Suggestion == "" {
			continue
		}
		fixed := spec[:e.Offset] + e.Suggestion + spec[e.Offset+e.Len:]
		_, err := p.Parse(fixed)
		if l := leftOver(e, err); l != nil {
			t.Errorf("Parse(%q): the suggestion in %q gives %v", spec, e.Message(), l)
		}
	}
	for _, r := range errs.Detail() {
		if r != '\n' && !unicode.IsPrint(r) {
			t.Errorf("Parse(%q): Detail has the character %q", spec, r)
		}
	}
}

// leftOver returns an error in err, the error for a spec with the suggestion
// of e in it, that the suggestion should have removed: any error in the text
// it replaced, the same kind of error starting in it, or a spec that is now too
// long. An error about more than that text can stay: in "MOND--", MON fixes
// MOND, and "MON--" still has too many hyphens.
func leftOver(e *ParseError, err error) *ParseError {
	var left *ParseErrors
	if !errors.As(err, &left) {
		return nil
	}
	end := e.Offset + len(e.Suggestion)
	for _, l := range *left {
		starts := l.Offset >= e.Offset && l.Offset < end
		inside := starts && l.Offset+l.Len <= end
		if inside || starts && l.Kind == e.Kind || l.Kind == ErrSpecTooLong {
			return l
		}
	}
	return nil
}

// FuzzParseErrors checks the errors of a parser with most options on.
func FuzzParseErrors(f *testing.F) {
	for _, tt := range parseErrorList {
		f.Add(tt.spec)
	}
	for _, spec := range []string{"@dayly", "@evry 5 min", "@every 1 hour, 30 mins", "0 0 * Sept MONDAY-FRIDAY", "0 0 0 0 MOND--", "@every 0.1 seconds"} {
		f.Add(spec)
	}
	f.Add("@evry " + strings.Repeat("0", MaxSpecLength-8) + "1s")         // a suggestion one byte too long
	f.Add("TZ=UTC" + strings.Repeat(" ", MaxSpecLength-16) + "@every 1w") // 168h, one byte too long
	p := NewParser(SecondOptional | Minute | Hour | Dom | Month | Dow | YearOptional | Extended | Hash | StrictDays | Descriptor)
	f.Fuzz(func(t *testing.T, spec string) {
		_, err := p.Parse(spec)
		checkParseError(t, spec, err)
		checkSuggestions(t, p, spec, err)
		_, err = p.WithHashKey("key").Parse(spec)
		checkParseError(t, spec, err)
	})
}
