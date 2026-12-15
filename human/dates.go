// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"regexp"
	"slices"
	"strconv"

	cron "github.com/netresearch/go-cron"
)

// months reads the months after "in".
func (r *reader) months() error {
	return r.names(fieldMonth, &r.month, monthNumber)
}

// names reads a list of names and ranges of them into the cron field at to.
func (r *reader) names(field string, to *string, value func(string) (int, bool)) error {
	return r.list(func() (bool, error) {
		start := r.pos
		first, ok := value(r.next(0))
		if !ok {
			return false, nil
		}
		r.pos++
		text := strconv.Itoa(first)
		if r.takeThru() {
			last, ok := value(r.next(0))
			if !ok {
				return false, r.unexpected()
			}
			r.pos++
			text += "-" + strconv.Itoa(last)
		}
		r.addItem(field, to, text, start)
		return true, nil
	})
}

// addItem adds text, which stands for the words from start on, to the cron
// field at to.
func (r *reader) addItem(field string, to *string, text string, start int) {
	if *to != "" {
		*to += ","
	}
	*to += text
	r.items = append(r.items, item{field, text, r.since(start)})
}

// days reads a choice of days.
func (r *reader) days() error {
	every := r.take(wordEvery)
	on := !every && r.take("on")
	start := r.pos
	switch {
	case every && r.take("day"), !every && !on && r.take("daily"):
		return nil
	case r.takeAny("weekday", "weekdays") != "":
		r.addItem(fieldDow, &r.dow, "1-5", start)
		return nil
	case r.takeAny("weekend", "weekends") != "":
		r.addItem(fieldDow, &r.dow, "0,6", start)
		return nil
	}
	if _, ok := dayNumber(r.next(0)); ok {
		return r.names(fieldDow, &r.dow, dayNumber)
	}
	return r.monthDays()
}

// monthDays reads days of the month, such as "the 1st and 15th of the month"
// or "the third Friday".
func (r *reader) monthDays() error {
	the := r.take("the")
	start := r.pos
	nth := slices.Index(ordinals, r.next(0)) + 1
	day, isDay := dayNumber(r.next(1))
	var err error
	switch {
	case the && r.take("weekday", "nearest", "the"):
		var ok bool
		if ok, err = r.ordinal("W", start); err == nil && !ok {
			err = r.unexpected()
		}
	case nth > 0 && isDay:
		r.pos += 2
		r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#"+strconv.Itoa(nth), start)
	case r.next(0) == "last" && isDay:
		r.pos += 2
		r.addItem(fieldDow, &r.dow, strconv.Itoa(day)+"#L", start)
	default:
		err = r.list(r.monthDay)
	}
	if err != nil || !r.take("of") {
		return err
	}
	r.takeAny("the", wordEvery)
	if !r.take("month") {
		return r.unexpected()
	}
	return nil
}

// monthDay reads a day of the month.
func (r *reader) monthDay() (bool, error) {
	mark := r.pos
	r.take("the")
	start := r.pos
	var text string
	switch {
	case r.take("first", "day"):
		text = "1"
	case r.take("last", "day"):
		text = "L"
	case r.take("last", "weekday"):
		text = "LW"
	default:
		ok, err := r.ordinal("", start)
		if !ok {
			r.pos = mark
		}
		return ok, err
	}
	r.addItem(fieldDom, &r.dom, text, start)
	return true, nil
}

var ordinalPattern = regexp.MustCompile(`^(\d+)(st|nd|rd|th)$`)

// ordinalNumber returns the number of an ordinal such as "15th".
func ordinalNumber(low string) (int, bool) {
	m := ordinalPattern.FindStringSubmatch(low)
	if len(m) == 0 || m[1] != "0" && m[1][0] == '0' {
		return 0, false
	}
	n := number(m[1])
	suffix := "th"
	if tens := n / 10 % 10; tens != 1 && n%10 >= 1 && n%10 <= 3 {
		suffix = []string{"st", "nd", "rd"}[n%10-1]
	}
	return n, m[2] == suffix
}

// ordinal reads a day of the month such as "15th", and adds it with suffix as
// the words from start on.
func (r *reader) ordinal(suffix string, start int) (bool, error) {
	day, ok := ordinalNumber(r.next(0))
	if !ok {
		return false, nil
	}
	r.pos++
	if day < 1 || day > 31 {
		return false, &cron.ParseErrors{limitError(r.text, r.words[r.pos-1].at, fieldDom, 1, 31)}
	}
	r.addItem(fieldDom, &r.dom, strconv.Itoa(day)+suffix, start)
	return true, nil
}
