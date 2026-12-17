// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// dayLogic says how a parser joins the two day fields when both name days. It
// runs on the days that are in both, or in either.
type dayLogic struct {
	either   bool
	starStep bool // with either: in both if a field starts with a star, as in "*/2"
	lenient  bool // takes a step past the end of the month, "*/31"
}

// findDayLogic returns how p joins the day fields of a spec in layout l.
func findDayLogic(p cron.Parser, l layout) dayLogic {
	const starBit = 1 << 63 // marks a field with a star
	sched, err := p.Parse(l.spec("0", "0 0 */2 * 1", "*"))
	if err != nil {
		return dayLogic{}
	}
	s, ok := sched.(*cron.SpecSchedule)
	if !ok {
		return dayLogic{}
	}
	_, err = p.Parse(l.spec("0", "0 0 */31 * 1", "*"))
	return dayLogic{either: s.DowOrDom, starStep: s.Dom&starBit != 0, lenient: err == nil}
}

// joinDays returns f with the day fields written so that the parser joins them
// as ph does.
func (p Parser) joinDays(ph *phrase, f fields) (fields, error) {
	if ph.join == joinEither && !p.logic.either {
		e := newError(ph.text, ph.joinWords, cron.ErrOptionRequired, "days that match either choice need a parser with the option")
		e.Options = []string{"DowOrDom"}
		return f, &cron.ParseErrors{e}
	}
	if ph.join == joinEither || !p.logic.either {
		return f, nil
	}
	if p.logic.starStep {
		most := lastDay - 1
		if p.logic.lenient {
			most = lastDay
		}
		if step, ok := starStep(ph.days, 1, lastDay, most); ok {
			f.dom = ph.withStep(fieldDom, step)
			return f, nil
		}
		if step, ok := starStep(ph.weekdays, 0, lastWeekday, lastWeekday+1); ok {
			f.dow = ph.withStep(fieldDow, step)
			return f, nil
		}
	}
	return f, oneError(ph.text, ph.joinWords, ErrNoCronForm,
		"%q has no cron spec for this parser: with DowOrDom, it runs on the days that match either choice", ph.at(ph.joinWords))
}

// starStep returns list as a cron field from lo to hi that starts with a star:
// the shortest step "*/n", with n up to most, that has only values of list, and
// the other values behind it. It reports false if there is no such step.
func starStep(list []int, lo, hi, most int) (string, bool) {
	for n := 1; n <= most; n++ {
		others, steps := slices.Clone(list), valueRun{lo, hi, n}.values(lo, hi)
		others = slices.DeleteFunc(others, func(v int) bool { return (v-lo)%n == 0 })
		if len(others)+len(steps) != len(list) {
			continue
		}
		text := "*/" + strconv.Itoa(n)
		if len(others) > 0 {
			text += "," + joinNumbers(others)
		}
		return text, true
	}
	return "", false
}

// withStep returns the cron field with step in place of its days by number or
// name, in front of the other items, such as "L" or "5#3".
func (ph *phrase) withStep(field, step string) string {
	items := []string{step}
	for _, it := range ph.items {
		if it.field == field && strings.ContainsAny(it.cron, "LW#") {
			items = append(items, it.cron)
		}
	}
	return strings.Join(items, ",")
}
