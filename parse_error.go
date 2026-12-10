// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ParseErrors lists what is wrong with a spec. Parse returns it as *ParseErrors:
//
//	var errs *cron.ParseErrors
//	if errors.As(err, &errs) {
//	    for _, e := range *errs {
//	        fmt.Println(e.Kind, e.Field, e.Got)
//	    }
//	}
type ParseErrors []*ParseError

// Error returns the first error's text.
func (e *ParseErrors) Error() string {
	if len(*e) == 0 {
		return "no errors"
	}
	return (*e)[0].Error()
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
	// number of fields.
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
	// Options names the parse options that accept the text, such as "DomL".
	Options []string
	// Err is the cause. It is never nil.
	Err error
}

// Error describes the error.
func (e *ParseError) Error() string {
	return e.Err.Error()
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
	// ErrEmpty is the kind for an empty spec.
	ErrEmpty ParseKindError = "empty"
	// ErrTooLong is the kind for a spec longer than MaxSpecLength.
	ErrTooLong ParseKindError = "too_long"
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
	// ErrNegative is the kind for a negative number.
	ErrNegative ParseKindError = "negative"
	// ErrExtraSeparator is the kind for too many hyphens or slashes.
	ErrExtraSeparator ParseKindError = "extra_separator"
	// ErrMissingPart is the kind for an item with a part left out, such as "5-".
	ErrMissingPart ParseKindError = "missing_part"
	// ErrEmptyItem is the kind for a field of commas only.
	ErrEmptyItem ParseKindError = "empty_item"
	// ErrWildcardRangeStart is the kind for a range that starts with a
	// wildcard, such as "*-5".
	ErrWildcardRangeStart ParseKindError = "wildcard_range_start"
	// ErrMalformed is the kind for an H or L expression that can't be read.
	ErrMalformed ParseKindError = "malformed"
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
	optDomL    = "DomL"
	optDomW    = "DomW"
	optDowNth  = "DowNth"
	optDowLast = "DowLast"
)

// newParseError returns the error for one mistake; got is the wrong text.
func newParseError(kind ParseKindError, got string, err error) *ParseError {
	return &ParseError{Kind: kind, Got: got, Offset: -1, Len: len(got), Err: err}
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

// withField sets the field's key on the parse error err, and returns it.
func withField(err error, name string) error {
	if e, ok := errors.AsType[*ParseError](err); ok {
		e.Field = name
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

// specError returns a parser error for spec as Parse returns it. An error
// about the parser, not the spec, stays as it is.
func specError(spec string, err error) error {
	e, ok := errors.AsType[*ParseError](err)
	if !ok {
		return err
	}
	e.Spec = spec
	return joinErrors([]*ParseError{e})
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
