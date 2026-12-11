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
	// ErrNoStandardFields is the kind for English in a parser without one of the
	// five standard fields.
	ErrNoStandardFields cron.ParseKindError = "no_standard_fields"
)

// span is where some words are in a text, in bytes.
type span struct{ off, n int }

// oneError returns an error about the words at s in text.
func oneError(text string, s span, kind cron.ParseKindError, format string, args ...any) error {
	e := &cron.ParseError{
		Kind: kind, Spec: text, Offset: s.off, Len: s.n, Got: text[s.off : s.off+s.n],
		Err: fmt.Errorf(format, args...),
	}
	if s.n == 0 {
		e.Offset = -1 // nothing to point at
	}
	return &cron.ParseErrors{e}
}
