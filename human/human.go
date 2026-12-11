// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

// Package human reads schedules written in English, such as "weekdays at 6pm"
// or "every 5 minutes", beside cron specs:
//
//	c := cron.New(cron.WithParser(human.New(cron.FullParser())))
//	c.AddFunc("weekdays at 6pm", task)
//	c.AddFunc("0 9 * * MON-FRI", task)
package human

import (
	"regexp"
	"strings"

	cron "github.com/netresearch/go-cron"
)

// Parser is a [cron.ScheduleParser] that reads English and cron specs. Make one
// with [New].
type Parser struct {
	cron    cron.Parser
	plain   layout // of a spec without seconds
	seconds layout // of a spec with seconds
}

var _ cron.NamedParser = Parser{}

// New returns a parser that reads schedules in English, and everything else as p
// does. It also uses p for the cron specs that English stands for, so p's options
// apply to them: "last day of the month" needs [cron.DomL], for example, which
// [cron.FullParser] has and [cron.StandardParser] doesn't.
func New(p cron.Parser) Parser {
	return Parser{cron: p, plain: findLayout(p, "0"), seconds: findLayout(p, "30")}
}

// Parse returns the schedule that text stands for, in English or as a cron spec.
// If text is neither, the error is a [*cron.ParseErrors].
func (p Parser) Parse(text string) (cron.Schedule, error) {
	sched, err := p.cron.Parse(text)
	if err == nil || looksLikeCron(text) {
		return sched, err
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
// "weekdays at 6pm". It returns a cron spec as it is. "Every 2 days at 9 am"
// has no cron spec, which is an error.
func (p Parser) Spec(text string) (string, error) {
	_, err := p.cron.Parse(text)
	if err == nil {
		return text, nil
	}
	if looksLikeCron(text) {
		return "", err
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

// zonePrefix matches a time zone in front of a text.
var zonePrefix = regexp.MustCompile(`^(?:CRON_)?TZ=\S*\s*`)

// cronWord matches what a field of a cron spec can be, right or wrong.
var cronWord = regexp.MustCompile(`^(?:\d+W?|LW?|H(?:\([\d-]*\))?|[-,/#]|(?i:` +
	`jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec|sun|mon|tue|wed|thu|fri|sat))+$`)

// looksLikeCron reports whether text, which need not be valid, was meant as a
// cron spec.
func looksLikeCron(text string) bool {
	if len(text) > cron.MaxSpecLength {
		return true
	}
	text = text[len(zonePrefix.FindString(text)):]
	if strings.HasPrefix(text, "@") || strings.ContainsAny(text, "*?") {
		return true
	}
	for word := range strings.FieldsSeq(text) {
		if !cronWord.MatchString(word) {
			return false
		}
	}
	return true
}

// layout says which fields a parser wants besides the five standard ones.
type layout struct {
	ok     bool // the parser accepts specs of this layout
	second bool // a seconds field in front
	year   bool // a year field behind
}

// spec returns the cron spec in this layout for the five standard fields.
func (l layout) spec(second, standard string) string {
	if l.second {
		standard = second + " " + standard
	}
	if l.year {
		standard += " *"
	}
	return standard
}

// findLayout returns the shortest layout in which p reads the five standard
// fields, and second as the seconds.
func findLayout(p cron.Parser, second string) layout {
	for _, l := range []layout{{}, {second: true}, {year: true}, {second: true, year: true}} {
		sched, err := p.Parse(l.spec(second, "59 23 5 4 3"))
		if err != nil {
			continue
		}
		s, ok := sched.(*cron.SpecSchedule)
		if ok && (s.Second == 1<<30) == (second == "30") &&
			s.Minute == 1<<59 && s.Hour == 1<<23 && s.Dom == 1<<5 && s.Month == 1<<4 && s.Dow == 1<<3 {
			l.ok = true
			return l
		}
	}
	return layout{}
}
