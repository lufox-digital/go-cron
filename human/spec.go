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
	second, minute, hour, _ := ph.clockFields()
	l := p.plain
	if second != "0" {
		l = p.seconds
	}
	if !l.ok {
		return "", secondsError(ph.text, ph.clauses[clauseTime])
	}
	spec := l.spec(second, strings.Join([]string{
		minute, hour, cmp.Or(ph.dom, "*"), cmp.Or(ph.month, "*"), cmp.Or(ph.dow, "*"),
	}, " "))
	if ph.zone != "" {
		spec = "CRON_TZ=" + ph.zone + " " + spec
	}
	return spec, nil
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
