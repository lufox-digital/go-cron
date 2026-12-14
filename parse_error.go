// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ParseErrors lists what is wrong with a spec. Parse returns it as
// *ParseErrors, and other functions may wrap it:
//
//	var errs *cron.ParseErrors
//	if errors.As(err, &errs) {
//	    for _, e := range *errs {
//	        fmt.Println(e.Kind, e.Field, e.Got)
//	    }
//	}
type ParseErrors []*ParseError

// Error returns one line: the first error's text, and how many more there are.
func (e *ParseErrors) Error() string {
	switch n := len(*e); n {
	case 0:
		return "no errors"
	case 1:
		return (*e)[0].Error()
	default:
		return fmt.Sprintf("%s (and %d more)", (*e)[0], n-1)
	}
}

// Unwrap returns the errors in the list.
func (e *ParseErrors) Unwrap() []error {
	list := make([]error, len(*e))
	for i, one := range *e {
		list[i] = one
	}
	return list
}

// ParseError is one thing that is wrong with a spec.
type ParseError struct {
	// Kind says what is wrong.
	Kind ParseKindError
	// Spec is the whole spec, as passed to Parse.
	Spec string
	// Field is the field's key in SpecAnalysis.Fields, such as "minute" or
	// "day_of_month". It is empty when the error is not about one field.
	Field string
	// Offset is where Got starts in Spec, in bytes, or -1 if the error has no
	// position.
	Offset int
	// Len is the length of Got in bytes. It is 0 where text is missing.
	Len int
	// Got is the wrong text, as written.
	Got string
	// Min and Max are the smallest and largest valid values, for the kinds
	// that have them: the values of a field, a step or an occurrence, or the
	// number of fields. Max is 0 for a step without a largest value.
	Min, Max int
	// Found is the number of fields in a spec with the wrong number of them.
	Found int
	// MinInterval is the shortest interval the parser accepts, when the
	// spec's is too short.
	MinInterval time.Duration
	// Part names the part of an item that is wrong: "start", "end", "step",
	// "weekday", "occurrence" or "offset". It is empty for a single value.
	Part string
	// Month is the month field of a spec whose day of the month never occurs.
	Month string
	// Options names the parse options that the text needs, such as "DomL". For
	// a wrong number of fields under a parser with no fields, it names the
	// option that a descriptor needs.
	Options []string
	// Suggestion is text that the parser accepts in place of Got, such as
	// "@daily" for "@dayly". It is empty when there is no likely one, or when
	// the spec with it would be longer than MaxSpecLength.
	Suggestion string
	// Err is the cause. Parse always sets it.
	Err error

	names bool // the value could have been a name, such as MON
}

// Error returns one line: the spec, the field if there is one, and what is
// wrong.
func (e *ParseError) Error() string {
	if e.Kind == ErrSpecTooLong {
		return e.Message() // the spec is too long to quote
	}
	return fmt.Sprintf("%q: %s", e.Spec, e.Message())
}

// Message returns the text of Error without the spec: the field if there is
// one, what is wrong, and the question about Suggestion if there is one.
func (e *ParseError) Message() string {
	text := e.message()
	if e.Field != "" {
		text = fieldWords(e.Field) + ": " + text
	}
	if e.Suggestion != "" {
		text += fmt.Sprintf(", did you mean %q?", e.Suggestion)
	}
	return text
}

// Unwrap returns the kind and the cause.
func (e *ParseError) Unwrap() []error {
	return []error{e.Kind, e.Err}
}

// ParseKindError says what is wrong with a spec. Each kind is an error that
// errors.Is finds in the error from Parse:
//
//	if errors.Is(err, cron.ErrOutOfRange) { ... }
//
// The text of a kind never changes, so a program can switch on it or look up
// a translation by it.
type ParseKindError string

// Error returns the kind's identifier, such as "out_of_range".
func (k ParseKindError) Error() string {
	return string(k)
}

// The kinds of error in a spec.
const (
	// ErrSpecEmpty is the kind for an empty spec. Its error also matches the
	// deprecated ErrEmptySpec.
	ErrSpecEmpty ParseKindError = "spec_empty"
	// ErrSpecTooLong is the kind for a spec longer than MaxSpecLength.
	ErrSpecTooLong ParseKindError = "spec_too_long"
	// ErrFieldCount is the kind for too few or too many fields.
	ErrFieldCount ParseKindError = "field_count"
	// ErrYearNotRecognized is the kind for a last field that has to be a year,
	// under YearOptional, and doesn't look like one.
	ErrYearNotRecognized ParseKindError = "year_not_recognized"
	// ErrTimeZoneInvalid is the kind for a time zone name that can't be one.
	ErrTimeZoneInvalid ParseKindError = "time_zone_invalid"
	// ErrTimeZoneUnknown is the kind for a time zone that doesn't load.
	ErrTimeZoneUnknown ParseKindError = "time_zone_unknown"
	// ErrDescriptorUnknown is the kind for an unknown descriptor, such as @dayly.
	ErrDescriptorUnknown ParseKindError = "descriptor_unknown"
	// ErrDurationInvalid is the kind for an unreadable @every duration.
	ErrDurationInvalid ParseKindError = "duration_invalid"
	// ErrIntervalTooShort is the kind for an @every interval below the minimum.
	ErrIntervalTooShort ParseKindError = "interval_too_short"
	// ErrOptionRequired is the kind for syntax that needs a parse option.
	ErrOptionRequired ParseKindError = "option_required"
	// ErrHashKeyRequired is the kind for H without a hash key.
	ErrHashKeyRequired ParseKindError = "hash_key_required"
	// ErrNeverOccurs is the kind for a day that none of the months have, under
	// StrictDays.
	ErrNeverOccurs ParseKindError = "never_occurs"
	// ErrOutOfRange is the kind for a value outside the field's limits.
	ErrOutOfRange ParseKindError = "out_of_range"
	// ErrReversedRange is the kind for a range that ends before it starts.
	ErrReversedRange ParseKindError = "reversed_range"
	// ErrStepNotPositive is the kind for a step of 0.
	ErrStepNotPositive ParseKindError = "step_not_positive"
	// ErrStepTooLarge is the kind for a step too large for its range.
	ErrStepTooLarge ParseKindError = "step_too_large"
	// ErrTooManyValues is the kind for a field that selects too many years.
	ErrTooManyValues ParseKindError = "too_many_values"
	// ErrUnknownValue is the kind for text that is not a number or a name.
	ErrUnknownValue ParseKindError = "unknown_value"
	// ErrNegativeValue is the kind for a negative number.
	ErrNegativeValue ParseKindError = "negative_value"
	// ErrExtraSeparator is the kind for too many hyphens or slashes.
	ErrExtraSeparator ParseKindError = "extra_separator"
	// ErrMissingPart is the kind for an item with a part left out, such as "5-".
	ErrMissingPart ParseKindError = "missing_part"
	// ErrEmptyItem is the kind for a field of commas only.
	ErrEmptyItem ParseKindError = "empty_item"
	// ErrWildcardRangeStart is the kind for a range that starts with a
	// wildcard, such as "*-5".
	ErrWildcardRangeStart ParseKindError = "wildcard_range_start"
	// ErrExpressionMalformed is the kind for an H or L expression that can't
	// be read.
	ErrExpressionMalformed ParseKindError = "expression_malformed"
)

// The parts of an item, for ParseError.Part.
const (
	partStart      = "start"
	partEnd        = "end"
	partStep       = "step"
	partWeekday    = "weekday"
	partOccurrence = "occurrence"
	partOffset     = "offset"
)

// The parse options that ParseError.Options names in more than one place.
const (
	optDomL       = "DomL"
	optDomW       = "DomW"
	optDowNth     = "DowNth"
	optDowLast    = "DowLast"
	optDescriptor = "Descriptor"
)

// newParseError returns the error for one mistake; got is the wrong text. Its
// Offset is 0, the start of the text that the caller was given.
func newParseError(kind ParseKindError, got string, err error) *ParseError {
	return &ParseError{Kind: kind, Got: got, Len: len(got), Err: err}
}

// optionError returns the error for text that needs a parse option.
func optionError(got, option string, err error) *ParseError {
	e := newParseError(ErrOptionRequired, got, err)
	e.Options = []string{option}
	return e
}

// withLimits sets the part and the smallest and largest valid values on the
// parse error err, and returns it.
func withLimits(err error, part string, least, most uint) error {
	if e, ok := errors.AsType[*ParseError](err); ok {
		e.Part = part
		e.Min, e.Max = int(least), int(most) // #nosec G115 -- limits are at most math.MaxInt
	}
	return err
}

// withCause puts what in front of the cause of the parse error err, and
// returns it.
func withCause(err error, what, expr string) error {
	if e, ok := errors.AsType[*ParseError](err); ok {
		e.Err = fmt.Errorf("%s in %q: %w", what, expr, e.Err)
	}
	return err
}

// withGot sets the wrong text on the parse error err, and returns it.
func withGot(err error, got string) error {
	if e, ok := errors.AsType[*ParseError](err); ok {
		e.Got, e.Len = got, len(got)
	}
	return err
}

// joinErrors returns list as an error, or nil if it is empty.
func joinErrors(list []*ParseError) error {
	if len(list) == 0 {
		return nil
	}
	errs := ParseErrors(list) // a copy of the header, or list would always be on the heap
	return &errs
}

// appendErrors adds the parse errors in err to list, their offsets moved right
// by off. A nil err adds nothing.
func appendErrors(list []*ParseError, err error, off int) []*ParseError {
	if err == nil {
		return list
	}
	return appendMoved(list, err, off)
}

// appendMoved is appendErrors for an error. Apart, so that the check for nil
// is inlined, which keeps parsing a valid spec fast.
func appendMoved(list []*ParseError, err error, off int) []*ParseError {
	var added []*ParseError
	if errs, ok := errors.AsType[*ParseErrors](err); ok {
		added = *errs
	} else if e, ok := errors.AsType[*ParseError](err); ok {
		added = append(added, e)
	} else {
		// Not a parse error, but an error: the spec must not pass.
		added = append(added, newParseError(ErrExpressionMalformed, "", err))
	}
	for _, e := range added {
		e.Offset += off
	}
	return append(list, added...)
}

// appendFieldErrors adds the parse errors in err to list, as errors of the
// field called name.
func appendFieldErrors(list []*ParseError, err error, name string) []*ParseError {
	if err == nil {
		return list
	}
	return appendNamed(list, err, name)
}

// appendNamed is appendFieldErrors for an error, apart as appendMoved is.
func appendNamed(list []*ParseError, err error, name string) []*ParseError {
	n := len(list)
	list = appendErrors(list, err, 0)
	for _, e := range list[n:] {
		e.Field = name
	}
	return list
}

// offsets returns where each of parts starts in s. They appear in s in order,
// with only separators between them.
func offsets(s string, parts []string) []int {
	starts := make([]int, len(parts))
	pos := 0
	for i, part := range parts {
		pos += strings.Index(s[pos:], part)
		starts[i] = pos
		pos += len(part)
	}
	return starts
}

// eachItem calls parse for every item of field's comma-separated list and
// returns all the errors, with offsets from the start of field. It reports an
// H item itself when hashEnabled is false.
func eachItem(field, name string, hashEnabled bool, parse func(item string) error) error {
	items, err := splitList(field, name)
	if err != nil {
		return err
	}
	var list []*ParseError
	var starts []int
	for i, item := range items {
		var err error
		if !hashEnabled && strings.HasPrefix(item, "H") && isHashItem(item) {
			err = hashOptionError(item)
		} else {
			err = parse(item)
		}
		if err == nil {
			continue
		}
		if starts == nil {
			starts = offsets(field, items)
		}
		list = appendErrors(list, err, starts[i])
	}
	return joinErrors(list)
}

// placeErrors finishes the errors in list and returns them as an error. It
// sets Spec and Suggestion, turns an offset within a field into one within
// spec, and sorts: a wrong number of fields first, because it can put every
// field after it in the wrong place, and the rest by offset.
func (p Parser) placeErrors(spec string, list []*ParseError) error {
	var starts map[string]int
	for _, e := range list {
		e.Spec = spec
		e.Suggestion = p.suggestion(e)
		if e.Field == "" {
			continue
		}
		if starts == nil {
			starts = p.fieldStarts(spec)
		}
		e.Offset += starts[e.Field]
	}
	slices.SortStableFunc(list, func(a, b *ParseError) int {
		if (a.Kind == ErrFieldCount) != (b.Kind == ErrFieldCount) {
			if a.Kind == ErrFieldCount {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Offset, b.Offset)
	})
	return joinErrors(list)
}

// fieldStarts returns where each field of spec starts, by its key.
func (p Parser) fieldStarts(spec string) map[string]int {
	base, tokens := specTokens(spec)
	at := offsets(spec[base:], tokens)
	starts := map[string]int{}
	if len(tokens) > 0 {
		starts[fieldYear] = base + at[len(at)-1]
	}
	for i, place := range p.tokenPlaces(tokens) {
		starts[fieldNames[place]] = base + at[i]
	}
	return starts
}

// specTokens returns the words of spec after its time zone, and where in spec
// the first of them can start.
func specTokens(spec string) (base int, tokens []string) {
	_, rest, err := splitTimezone(spec)
	if err != nil {
		return len(spec), nil
	}
	// rest ends where spec does, less any space, so the last match is the one.
	return strings.LastIndex(spec, rest), strings.Fields(rest)
}

// tokenPlaces returns the field that each of a spec's words is, as indexes of
// places. A year, and words past the last field, have none. When there are
// too few words, the fields that are missing are the last ones.
func (p Parser) tokenPlaces(tokens []string) []int {
	written, _, err := p.handleYearExtraction(tokens)
	if err != nil {
		written = tokens
	}
	options, _, _ := processOptionalFlags(p.options)
	n := min(len(written), countConfiguredFields(options))
	taken := writtenPlaces(p.options, n)
	var indexes []int
	for i, place := range places {
		if taken&place != 0 && len(indexes) < n {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

// copyError returns err, or a deep copy if it is a *ParseErrors. A caller that
// changes its errors must not change what another caller gets from the cache.
func copyError(err error) error {
	errs, ok := errors.AsType[*ParseErrors](err)
	if !ok {
		return err
	}
	list := make([]*ParseError, len(*errs))
	for i, e := range *errs {
		one := *e
		one.Options = slices.Clone(e.Options)
		list[i] = &one
	}
	return joinErrors(list)
}

// maxExcess is how much of a too long spec's excess its error quotes, in bytes.
const maxExcess = 20

// excessStart returns the start of excess, at most maxExcess bytes, without a
// part of a character at either end.
func excessStart(excess string) string {
	for excess != "" && !utf8.RuneStart(excess[0]) {
		excess = excess[1:]
	}
	if len(excess) <= maxExcess {
		return excess
	}
	end := maxExcess
	for end > 0 && !utf8.RuneStart(excess[end]) {
		end--
	}
	return excess[:end]
}

// messages has the text for each kind of error. A value goes without quotes
// only where the parser has read it, so that it holds nothing unprintable.
var messages = map[ParseKindError]func(*ParseError) string{
	ErrSpecEmpty: func(*ParseError) string { return "the spec is empty" },
	ErrSpecTooLong: func(e *ParseError) string {
		return fmt.Sprintf("the spec is %d bytes long, the limit is %d: the excess starts %q",
			len(e.Spec), MaxSpecLength, excessStart(e.Got))
	},
	ErrFieldCount: fieldCountMessage,
	ErrYearNotRecognized: func(e *ParseError) string {
		return fmt.Sprintf("%q is not a year, expected %d or more", e.Got, minWrittenYear)
	},
	ErrTimeZoneInvalid: func(e *ParseError) string {
		if cause := errors.Unwrap(e.Err); cause != nil {
			return fmt.Sprintf("time zone %q: %v", e.Got, cause)
		}
		return fmt.Sprintf("time zone %q is not valid", e.Got)
	},
	ErrTimeZoneUnknown:   func(e *ParseError) string { return fmt.Sprintf("unknown time zone %q", e.Got) },
	ErrDescriptorUnknown: func(e *ParseError) string { return fmt.Sprintf("unknown descriptor %q", e.Got) },
	ErrDurationInvalid: func(e *ParseError) string {
		return fmt.Sprintf("%q is not a duration such as 1h30m", e.Got)
	},
	ErrIntervalTooShort: func(e *ParseError) string {
		return fmt.Sprintf("%s is shorter than the minimum, %v", e.Got, e.MinInterval)
	},
	ErrOptionRequired: func(e *ParseError) string {
		return fmt.Sprintf("%q needs the parse option %s", e.Got, strings.Join(e.Options, " or "))
	},
	ErrHashKeyRequired: func(e *ParseError) string {
		return fmt.Sprintf("%q needs a hash key: use ParseWithHashKey or WithHashKey", e.Got)
	},
	ErrNeverOccurs: func(e *ParseError) string {
		return fmt.Sprintf("%q matches no day when the month is %q", e.Got, e.Month)
	},
	ErrOutOfRange: func(e *ParseError) string {
		if e.Field == fieldNames[5] && e.names {
			return e.Got + " is out of range, valid values are 0 through 7 or SUN through SAT" // 0 and 7 are both Sunday
		}
		return fmt.Sprintf("%s is out of range, valid values are %d through %d", e.Got, e.Min, e.Max)
	},
	ErrReversedRange: func(e *ParseError) string {
		ends, _, _ := strings.Cut(e.Got, "/")
		return ends + " ends before it starts"
	},
	ErrStepNotPositive: func(e *ParseError) string {
		return fmt.Sprintf("step %s is too small, the minimum is %d", e.Got, e.Min)
	},
	ErrStepTooLarge: func(e *ParseError) string {
		if e.Max == 0 {
			return fmt.Sprintf("step %s is too large", e.Got)
		}
		return fmt.Sprintf("step %s is too large, the maximum is %d", e.Got, e.Max)
	},
	ErrTooManyValues: func(*ParseError) string { return fmt.Sprintf("selects more than %d years", maxYearsPerField) },
	ErrUnknownValue: func(e *ParseError) string {
		if e.names {
			return fmt.Sprintf("%q is not a number or a name", e.Got)
		}
		return fmt.Sprintf("%q is not a number", e.Got)
	},
	ErrNegativeValue: func(e *ParseError) string { return e.Got + " is negative" },
	ErrExtraSeparator: func(e *ParseError) string {
		if strings.Count(e.Got, "/") > 1 {
			return fmt.Sprintf("%q has too many slashes", e.Got)
		}
		return fmt.Sprintf("%q has too many hyphens", e.Got)
	},
	ErrMissingPart:         missingPartMessage,
	ErrEmptyItem:           func(e *ParseError) string { return fmt.Sprintf("%q has no values", e.Got) },
	ErrWildcardRangeStart:  func(e *ParseError) string { return fmt.Sprintf("%q cannot start a range", e.Got) },
	ErrExpressionMalformed: malformedMessage,
}

// message says what is wrong, without the field and the suggestion.
func (e *ParseError) message() string {
	if text, ok := messages[e.Kind]; ok {
		return text(e)
	}
	if e.Err != nil {
		return oneLine.Replace(e.Err.Error()) // a kind from another package
	}
	return string(e.Kind)
}

// oneLine joins the lines of an error from another package, such as one from
// errors.Join, so that Error stays one line.
var oneLine = strings.NewReplacer("\r\n", "; ", "\n", "; ", "\r", "; ")

// fieldCountMessage is the text for ErrFieldCount.
func fieldCountMessage(e *ParseError) string {
	if e.Max == 0 && len(e.Options) > 0 {
		return "the parser has no fields, and a descriptor such as @daily needs the parse option " + e.Options[0]
	}
	if e.Max == 0 {
		return "the parser accepts only descriptors such as @daily"
	}
	fields := "fields"
	if e.Found == 1 {
		fields = "field"
	}
	expected := strconv.Itoa(e.Max)
	switch e.Max - e.Min {
	case 0:
	case 1:
		expected = fmt.Sprintf("%d or %d", e.Min, e.Max)
	default:
		expected = fmt.Sprintf("%d through %d", e.Min, e.Max)
	}
	return fmt.Sprintf("found %d %s, expected %s", e.Found, fields, expected)
}

// missingPartMessage is the text for ErrMissingPart.
func missingPartMessage(e *ParseError) string {
	switch e.Part {
	case partStart, partEnd:
		return "the range has no " + e.Part
	case partWeekday:
		return "the weekday before # is missing"
	case partOccurrence:
		return "the occurrence after # is missing"
	case "":
		return "the value is missing"
	default:
		return "the " + e.Part + " is missing"
	}
}

// malformedMessage is the text for ErrExpressionMalformed.
func malformedMessage(e *ParseError) string {
	switch {
	case strings.HasPrefix(e.Got, "H"):
		return fmt.Sprintf("%q is not a valid H expression", e.Got)
	case e.Got == "" && e.Err != nil:
		return e.Err.Error()
	default:
		return fmt.Sprintf("%q is not a valid L expression", e.Got)
	}
}

// fieldWords returns the words for a field's key.
func fieldWords(field string) string {
	switch field {
	case fieldNames[3]:
		return "day of the month"
	case fieldNames[5]:
		return "day of the week"
	default:
		return field
	}
}
