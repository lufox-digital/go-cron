// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxDetails is how many errors Detail shows. Each one's line can be as long
// as the spec, so a spec with hundreds of them would give a very long text.
const maxDetails = 20

// Detail returns several lines: the spec, and below it every error, marked at
// its place, the last one in the spec first:
//
//	60 * 32 13 *
//	|    |  |- month: 13 is out of range, valid values are 1 through 12
//	|    |
//	|    |- day of the month: 32 is out of range, valid values are 1 through 31
//	|
//	|- minute: 60 is out of range, valid values are 0 through 59
//
// It shows at most 20 errors and then how many more there are. The markers
// line up in a fixed-width font when every character is one column wide; wide
// characters, emoji and combining accents shift them. An empty spec or one
// that is too long gives the one line of Error.
func (e *ParseErrors) Detail() string {
	list := *e
	if len(list) == 0 || list[0].Kind == ErrSpecEmpty || list[0].Kind == ErrSpecTooLong {
		return e.Error()
	}
	spec := list[0].Spec
	shown := list[:min(len(list), maxDetails)]
	marks := make([]mark, len(shown))
	for i, one := range shown {
		marks[i] = mark{one.column(spec), one.Message()}
	}
	slices.SortStableFunc(marks, func(a, b mark) int { return cmp.Compare(a.column, b.column) })

	lines := []string{strings.Map(printable, spec)}
	for end := len(marks); end > 0; {
		start := end - 1
		for start > 0 && marks[start-1].column == marks[end-1].column {
			start--
		}
		left := bars(marks[:start])
		if end < len(marks) {
			lines = append(lines, bars(marks[:end]))
		}
		for _, m := range marks[start:end] {
			lines = append(lines, left+strings.Repeat(" ", m.column-len(left))+"|- "+m.text)
		}
		end = start
	}
	if rest := len(list) - len(shown); rest > 0 {
		lines = append(lines, fmt.Sprintf("(and %d more)", rest))
	}
	return strings.Join(lines, "\n")
}

// mark is an error's text and the column of Detail it stands in.
type mark struct {
	column int
	text   string
}

// bars returns a line with a bar in the column of each of marks, which are in
// the order of their columns.
func bars(marks []mark) string {
	var line strings.Builder
	for _, m := range marks {
		if m.column >= line.Len() {
			line.WriteString(strings.Repeat(" ", m.column-line.Len()) + "|")
		}
	}
	return line.String()
}

// column returns the column of spec that e is at, counted in characters. A
// missing field is one place after the spec's end.
func (e *ParseError) column(spec string) int {
	at := min(max(e.Offset, 0), len(spec)) // a caller may have changed it
	column := utf8.RuneCountInString(spec[:at])
	if e.Kind == ErrFieldCount && e.Len == 0 {
		column++
	}
	return column
}

// printable returns r, or a stand-in of the same width if r doesn't print.
func printable(r rune) rune {
	switch {
	case unicode.IsSpace(r):
		return ' '
	case unicode.IsPrint(r):
		return r
	default:
		return '?'
	}
}
