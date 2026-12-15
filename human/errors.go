// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"errors"
	"fmt"
	"strings"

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
	// ErrNoteMismatch is the kind for a note, such as "(every 7 minutes)",
	// that the values it is about don't follow, and for a clause on short
	// months, such as "; the 31st runs only in months that have one", that is
	// about a day the schedule doesn't have or that every month has, or that
	// gives the wrong number of days in a month.
	ErrNoteMismatch cron.ParseKindError = "note_mismatch"
	// ErrNoStandardFields is the kind for English in a parser without one of the
	// five standard fields.
	ErrNoStandardFields cron.ParseKindError = "no_standard_fields"
	// ErrLanguageUnsupported is the kind for a language mark, such as
	// "@lang-fr", of a language that the package does not read.
	ErrLanguageUnsupported cron.ParseKindError = "language_unsupported"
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

// rejected returns err, the wrapped parser's error for the spec of ph, as an
// error about the words of ph.
func rejected(ph *phrase, err error) error {
	errs, ok := errors.AsType[*cron.ParseErrors](err)
	if !ok || len(*errs) == 0 {
		return err
	}
	e := *(*errs)[0]
	s := ph.wordsFor(&e)
	e.Spec, e.Got, e.Offset, e.Len = ph.text, ph.at(s), s.off, s.n
	if month, ok := ph.fieldWords(fieldMonth); ok && e.Month != "" {
		e.Month = ph.at(month)
	}
	return &cron.ParseErrors{&e}
}

// wordsFor returns the words that e, an error about the spec of ph, is about.
func (ph *phrase) wordsFor(e *cron.ParseError) span {
	for _, it := range ph.items {
		if it.field == e.Field && it.cron == e.Got {
			return it.words
		}
	}
	if s, ok := ph.fieldWords(e.Field); ok {
		return s
	}
	if ph.repeat != nil {
		return ph.repeat.words
	}
	return span{0, len(ph.text)}
}

// fieldWords returns the words that stand for a field of the cron spec.
func (ph *phrase) fieldWords(field string) (span, bool) {
	var s span
	for _, it := range ph.items {
		if it.field != field {
			continue
		}
		if s.n == 0 {
			s.off = it.words.off
		}
		s.n = it.words.off + it.words.n - s.off
	}
	return s, s.n > 0
}

// suggest returns the word for a schedule that low, which is in lower case,
// was probably meant as, or "" if there is none.
func suggest(low string) string {
	found := ""
	for _, word := range suggestions {
		if len(word) < 4 || !isNear(low, strings.ToLower(word)) {
			continue
		}
		if found != "" && found != word {
			return ""
		}
		found = word
	}
	return found
}

// isNear reports whether one letter added, removed, replaced, or swapped with
// the next one, turns a into b.
func isNear(a, b string) bool {
	for a != "" && b != "" && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for a != "" && b != "" && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	swapped := len(a) == 2 && len(b) == 2 && a[0] == b[1] && a[1] == b[0]
	return swapped || len(a) <= 1 && len(b) <= 1
}
