// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// specFor returns the cron spec for ph.
func (p Parser) specFor(ph *phrase) (string, error) {
	if err := ph.checkWrap(); err != nil {
		return "", err
	}
	spec, err := p.zonelessSpec(ph)
	if err != nil {
		return "", err
	}
	if ph.zone != "" {
		spec = "CRON_TZ=" + ph.zone + " " + spec
	}
	return spec, nil
}

// fields are the fields of a cron spec.
type fields struct{ second, minute, hour, dom, month, dow string }

// starOr returns text, or other if text is a star.
func starOr(text, other string) string {
	if text == "*" {
		return other
	}
	return text
}

// zonelessSpec is specFor without the time zone.
func (p Parser) zonelessSpec(ph *phrase) (string, error) {
	if err := ph.checkRepeat(); err != nil {
		return "", err
	}
	if ph.repeat.isCountedDays() && len(ph.clocks) > 0 {
		s := ph.repeat.words
		return "", oneError(ph.text, s, ErrNoCronForm, "%q at a time of the day has no cron spec", ph.at(s))
	}
	if ph.repeat.isInterval() || ph.repeat.isCountedDays() {
		return ph.repeat.interval(), nil
	}
	f := fields{dom: cmp.Or(ph.dom, "*"), month: cmp.Or(ph.month, "*"), dow: cmp.Or(ph.dow, "*")}
	if ph.times != nil {
		f.second, f.minute, f.hour = ph.times.fields()
	} else {
		f.second, f.minute, f.hour, _ = ph.clockFields()
	}
	if ph.join != joinNone {
		var err error
		if f, err = p.joinDays(ph, f); err != nil {
			return "", err
		}
	}
	words := ph.clauses[clauseTime]
	if ph.repeat != nil {
		var err error
		if f, err = ph.repeatFields(f); err != nil {
			return "", err
		}
		words = ph.repeat.words
	}
	l, err := p.layoutFor(ph, f.second, words)
	if err != nil {
		return "", err
	}
	return l.spec(f.second, strings.Join([]string{f.minute, f.hour, f.dom, f.month, f.dow}, " "), cmp.Or(ph.year, "*")), nil
}

// layoutFor returns the layout of the spec for ph, whose seconds are second. It
// returns the error for a parser without the seconds, or without the year, at
// the words of the time, or at the years.
func (p Parser) layoutFor(ph *phrase, second string, words span) (layout, error) {
	if second != "0" && !p.seconds.ok {
		return layout{}, secondsError(ph.text, words)
	}
	l := p.plain
	switch {
	case ph.year != "" && second != "0":
		l = p.secondsYear
	case ph.year != "":
		l = p.plainYear
	case second != "0":
		l = p.seconds
	}
	switch {
	case l.ok:
		return l, nil
	case ph.year != "":
		return layout{}, yearError(ph.text, ph.clauses[clauseYear])
	}
	return layout{}, secondsError(ph.text, words)
}

// yearError returns the error for a year, at s in text, for a parser without
// the field.
func yearError(text string, s span) error {
	e := newError(text, s, cron.ErrOptionRequired, "years need a parser with the field")
	e.Options = []string{"Year", "YearOptional"}
	return &cron.ParseErrors{e}
}

// secondsError returns the error for a schedule with seconds, at s in text, for
// a parser without them.
func secondsError(text string, s span) error {
	e := newError(text, s, cron.ErrOptionRequired, "seconds need a parser with the field")
	e.Options = []string{"Second", "SecondOptional"}
	return &cron.ParseErrors{e}
}

// clockFields returns the cron fields for the times of ph, midnight if it has
// none. It reports false if no spec has just these times.
func (ph *phrase) clockFields() (second, minute, hour string, ok bool) {
	clocks := ph.clocks
	if len(clocks) == 0 {
		clocks = []clock{{}}
	}
	var seconds, minutes, hours []int
	for _, c := range clocks {
		seconds = append(seconds, c.second)
		minutes = append(minutes, c.minute)
		hours = append(hours, c.hour)
	}
	seconds, minutes, hours = unique(seconds), unique(minutes), unique(hours)
	different := make(map[clock]bool, len(clocks))
	for _, c := range clocks {
		different[c] = true
	}
	// A spec runs at every minute in every hour that it has.
	ok = len(different) == len(seconds)*len(minutes)*len(hours)
	return joinNumbers(seconds), joinNumbers(minutes), joinNumbers(hours), ok
}

// unique returns list sorted, with each number once.
func unique(list []int) []int {
	slices.Sort(list)
	return slices.Compact(list)
}

// joinNumbers returns list as a cron field.
func joinNumbers(list []int) string {
	text := make([]string, len(list))
	for i, n := range list {
		text[i] = strconv.Itoa(n)
	}
	return strings.Join(text, ",")
}
