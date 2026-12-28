// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

// Package human reads schedules written in English, such as "weekdays at 6pm"
// or "every 5 minutes", beside cron specs. A text in English starts with
// "@lang-en":
//
//	c := cron.New(cron.WithParser(human.New(cron.FullParser())))
//	c.AddFunc("@lang-en weekdays at 6pm", task)
//	c.AddFunc("0 9 * * MON-FRI", task)
package human

import (
	"strconv"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// A text in English starts with langEnglish. Every text that starts with
// langMark, in any case, is read as one, so that another language gets an error
// that says so, not one about a cron descriptor. White space and a time zone in
// front of the mark are looked through; a zone there is an error.
const (
	langMark    = "@lang-"
	langEnglish = langMark + "en"
)

// space is the white space around words, as \s matches it.
const space = " \t\n\f\r"

// isEnglish reports whether text is for the English reader: it has the mark
// after white space, or after a time zone, which is then in the wrong place. A
// text over the length limit is not: the wrapped parser rejects it.
func isEnglish(text string) bool {
	if len(text) > cron.MaxSpecLength {
		return false
	}
	text = strings.TrimLeft(text, space)
	return hasMark(text) || hasMark(text[len(zonePrefix.FindString(text)):])
}

// hasMark reports whether text starts with langMark, in any case.
func hasMark(text string) bool {
	return len(text) >= len(langMark) && strings.EqualFold(text[:len(langMark)], langMark)
}

// Parser is a [cron.ScheduleParser] that reads English and cron specs. Make one
// with [New].
type Parser struct {
	cron        cron.Parser
	plain       layout   // of a spec without seconds
	seconds     layout   // of a spec with seconds
	plainYear   layout   // of a spec with a year and without seconds
	secondsYear layout   // of a spec with a year and seconds
	logic       dayLogic // of a spec that names days in both day fields
}

var _ cron.NamedParser = Parser{}

// New returns a parser that reads schedules in English, after "@lang-en", and
// everything else as p does. English without the mark is not recognized: it
// gets p's error. New also uses p for the cron specs that English stands for, so
// p's options apply to them: "last day of the month" needs [cron.DomL], for
// example, which [cron.FullParser] has and [cron.StandardParser] doesn't.
func New(p cron.Parser) Parser {
	plain := findLayout(p, "0", "*")
	return Parser{
		cron: p, plain: plain, seconds: findLayout(p, "30", "*"),
		plainYear: findLayout(p, "0", probeYear), secondsYear: findLayout(p, "30", probeYear),
		logic: findDayLogic(p, plain),
	}
}

// Parse returns the schedule that text stands for: in English if it starts with
// "@lang-en", after white space, and as the wrapped parser reads it otherwise.
// A time zone comes after the mark. An error for a text in English is a
// [*cron.ParseErrors].
func (p Parser) Parse(text string) (cron.Schedule, error) {
	if !isEnglish(text) {
		return p.cron.Parse(text)
	}
	return p.english(text)
}

// ParseNamed is Parse for the job called name, which is the hash key of an H
// expression in a cron spec.
func (p Parser) ParseNamed(text, name string) (cron.Schedule, error) {
	p.cron = p.cron.WithHashKey(name)
	return p.Parse(text)
}

// Spec returns the cron spec that text stands for, such as "0 18 * * 1-5" for
// "@lang-en weekdays at 6pm". It returns a cron spec as it is, if the wrapped
// parser accepts it; a spec with H needs a parser with a hash key, as from
// [cron.Parser.WithHashKey]. "@lang-en every 2 days at 9 am" has no cron spec,
// which is an error.
func (p Parser) Spec(text string) (string, error) {
	if !isEnglish(text) {
		if _, err := p.cron.Parse(text); err != nil {
			return "", err
		}
		return text, nil
	}
	ph, err := p.read(text)
	if err != nil {
		return "", err
	}
	spec, _, err := p.translate(ph)
	return spec, err
}

// english is Parse for a text in English.
func (p Parser) english(text string) (cron.Schedule, error) {
	ph, err := p.read(text)
	if err != nil {
		return nil, err
	}
	if ph.repeat.isCountedDays() && len(ph.clocks) > 0 {
		return p.everyDays(ph)
	}
	_, sched, err := p.translate(ph)
	return sched, err
}

// translate returns the cron spec for ph, and the schedule for that.
func (p Parser) translate(ph *phrase) (string, cron.Schedule, error) {
	spec, err := p.specFor(ph)
	if err != nil {
		return "", nil, err
	}
	sched, err := p.cron.Parse(spec)
	if err != nil {
		return "", nil, rejected(ph, err)
	}
	return spec, sched, nil
}

// read returns what text, which is in English, says.
func (p Parser) read(text string) (*phrase, error) {
	if !p.plain.ok {
		return nil, oneError(text, span{}, ErrNoStandardFields,
			"English schedules need a parser with the fields minute, hour, day of the month, month and day of the week")
	}
	return read(text)
}

// layout says which fields a parser wants besides the five standard ones.
type layout struct {
	ok     bool // the parser accepts specs of this layout
	second bool // a seconds field in front
	year   bool // a year field behind
}

// probeYear is the year that findLayout looks for, to find where a parser
// takes a year.
const probeYear = "2027"

// spec returns the cron spec in this layout for the five standard fields.
func (l layout) spec(second, standard, year string) string {
	if l.second {
		standard = second + " " + standard
	}
	if l.year {
		standard += " " + year
	}
	return standard
}

// findLayout returns the shortest layout in which p reads the five standard
// fields, second as the seconds and year as the year. With the year "*" it
// is any layout; with probeYear only one that has a year field, where the
// schedule has that year and no other.
func findLayout(p cron.Parser, second, year string) layout {
	for _, l := range []layout{{}, {second: true}, {year: true}, {second: true, year: true}} {
		if year != "*" && !l.year {
			continue
		}
		sched, err := p.Parse(l.spec(second, "59 23 5 4 3", year))
		if err != nil {
			continue
		}
		s, ok := sched.(*cron.SpecSchedule)
		if ok && (s.Second == 1<<30) == (second == "30") && hasYear(s, year) &&
			s.Minute == 1<<59 && s.Hour == 1<<23 && s.Dom == 1<<5 && s.Month == 1<<4 && s.Dow == 1<<3 {
			l.ok = true
			return l
		}
	}
	return layout{}
}

// hasYear reports whether s has year, which is "*" for any, as its only year.
func hasYear(s *cron.SpecSchedule, year string) bool {
	if year == "*" {
		return true
	}
	n, _ := strconv.Atoi(year)
	_, ok := s.Year[n]
	return ok && len(s.Year) == 1
}
