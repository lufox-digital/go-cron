// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"fmt"

	cron "github.com/netresearch/go-cron"
)

// The kinds of error in an English schedule, besides those of package cron.
const (
	// ErrUnknownWord is the kind for a word that is not about a schedule.
	ErrUnknownWord cron.ParseKindError = "unknown_word"
	// ErrMisplacedWord is the kind for words that don't fit with the rest.
	ErrMisplacedWord cron.ParseKindError = "misplaced_word"
	// ErrMissingWord is the kind for a text that ends too early.
	ErrMissingWord cron.ParseKindError = "missing_word"
	// ErrTimeInvalid is the kind for a time of the day that doesn't exist or
	// could be one of two.
	ErrTimeInvalid cron.ParseKindError = "time_invalid"
	// ErrNoCronForm is the kind for a schedule that no cron spec stands for.
	ErrNoCronForm cron.ParseKindError = "no_cron_form"
	// ErrUneven is the kind for "every N" of a unit when a larger unit is no
	// multiple of N, so that it's not clear from where to count.
	ErrUneven cron.ParseKindError = "uneven"
	// ErrNoStandardFields is the kind for English in a parser without one of the
	// five standard fields.
	ErrNoStandardFields cron.ParseKindError = "no_standard_fields"
)

// span is where some words are in a text, in bytes.
type span struct{ off, n int }

// newError returns an error about the words at s in text.
func newError(text string, s span, kind cron.ParseKindError, format string, args ...any) *cron.ParseError {
	e := &cron.ParseError{
		Kind: kind, Spec: text, Offset: s.off, Len: s.n, Got: text[s.off : s.off+s.n],
		Err: fmt.Errorf(format, args...),
	}
	if s.n == 0 {
		e.Offset = -1 // nothing to point at
	}
	return e
}

// oneError returns newError's error as Parse does.
func oneError(text string, s span, kind cron.ParseKindError, format string, args ...any) error {
	return &cron.ParseErrors{newError(text, s, kind, format, args...)}
}

// limitError returns the error for a value of field, at s in text, that has to
// be from least to most.
func limitError(text string, s span, field string, least, most int) *cron.ParseError {
	e := newError(text, s, cron.ErrOutOfRange, "must be from %d to %d", least, most)
	e.Field, e.Min, e.Max = field, least, most
	return e
}
