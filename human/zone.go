// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"regexp"
	"slices"
	"strings"
	"time"

	cron "github.com/netresearch/go-cron"
)

// zoneAreas are the parts of the tz database in which a city is looked up: the
// areas that descriptions leave out, and the ones inside of them.
var zoneAreas = []string{
	"Africa", "America", "Antarctica", "Arctic", "Asia", "Atlantic", "Australia", "Europe", "Indian", "Pacific",
	"America/Argentina", "America/Indiana", "America/Kentucky", "America/North_Dakota",
}

// maxCityWords is how many words the name of a city can have.
const maxCityWords = 4

// findZone returns the name of the time zone called name in the tz database.
func findZone(name string) (string, bool) {
	name = capitalize(name)
	names := []string{name}
	if !strings.Contains(name, "/") {
		names = names[:0]
		for _, area := range zoneAreas {
			names = append(names, area+"/"+name)
		}
	}
	for _, name := range names {
		if _, err := time.LoadLocation(name); err == nil {
			return name, true
		}
	}
	return "", false
}

var zoneWord = regexp.MustCompile(`[^/_-]+`)

// capitalize returns name with capitals as in the tz database, which matter on
// most systems. A word that has both capitals and small letters, such as
// McMurdo, stays as it is.
func capitalize(name string) string {
	if name == strings.ToUpper(name) {
		name = strings.ToLower(name)
	}
	return zoneWord.ReplaceAllStringFunc(name, func(word string) string {
		if word != strings.ToLower(word) || slices.Contains([]string{"of", "es", "au"}, word) {
			return word
		}
		return strings.ToUpper(word[:1]) + word[1:]
	})
}

// unknownZone returns the error for a time zone, at s in text, that isn't one.
func unknownZone(text string, s span) error {
	return oneError(text, s, cron.ErrTimeZoneUnknown, "unknown time zone %q", text[s.off:s.off+s.n])
}

// prefixZone reads the time zone from prefix, which is at start in the text.
func (r *reader) prefixZone(start int, prefix string) error {
	if prefix == "" {
		return nil
	}
	prefix = strings.TrimRight(prefix, space)
	eq := strings.Index(prefix, "=") + 1
	name := prefix[eq:]
	if n := len(name); n > 2 && (name[0] == '"' || name[0] == '\'') && name[n-1] == name[0] {
		name = name[1 : n-1]
	}
	if name == "" {
		return unknownZone(r.text, span{start, len(prefix)})
	}
	if _, err := time.LoadLocation(name); err != nil {
		return unknownZone(r.text, span{start + eq, len(prefix) - eq})
	}
	r.zone = name
	return r.addClause(clauseZone, span{start, len(prefix)})
}

// cityWords returns how many words, "time" behind them not counted, name a
// city that comes next, or could: no word of theirs has another meaning.
func (r *reader) cityWords() int {
	known := false
	for n := 1; n <= maxCityWords && r.next(n-1) != ""; n++ {
		known = known || isKnown(r.next(n-1))
		if r.next(n) != "time" {
			continue
		}
		if _, ok := findZone(r.cityName(n)); ok || !known {
			return n
		}
		return 0
	}
	return 0
}

// cityName returns the next n words as the name of a zone.
func (r *reader) cityName(n int) string {
	words := make([]string, n)
	for i := range words {
		words[i] = r.at(r.words[r.pos+i].at)
	}
	return strings.Join(words, "_")
}

// zoneClause reads a time zone, with the shift that a description gives it.
func (r *reader) zoneClause() error {
	start := r.pos
	n := r.cityWords()
	switch {
	case r.take(wordUTC):
		r.take("time")
		r.zone = "UTC"
		return r.shifts()
	case n == 0 && strings.Contains(r.next(0), "/"):
		n = 1
	case n == 0:
		return r.unexpected()
	}
	name, ok := findZone(r.cityName(n))
	r.pos += n
	if !ok {
		return unknownZone(r.text, r.since(start))
	}
	r.take("time")
	r.zone = name
	return r.shifts()
}

// shifts reads how far a time zone is from others, such as ", 5 hours behind
// UTC, 4 hours from March to November". The zone itself says that, so it has
// no effect.
func (r *reader) shifts() error {
	for first := true; ; first = false {
		mark := r.pos
		r.take(",")
		if !r.shift(first) {
			r.pos = mark
			return nil
		}
	}
}

// shift reads one shift, and reports whether it did. Only the ones behind the
// first can leave out from what the shift is.
func (r *reader) shift(first bool) bool {
	r.take("and")
	same := r.take("the", "same", "as")
	if !same && !r.hours() {
		return false
	}
	far := r.takeAny("behind", "ahead") != ""
	r.take("of")
	named := r.take(wordUTC) || r.take("the", "scheduler's", "time")
	if n := r.cityWords(); !named && n > 0 {
		r.pos += n + 1 // and "time"
		named = true
	}
	_, from := monthNumber(r.next(1))
	_, to := monthNumber(r.next(3))
	season := r.next(0) == wordFrom && from && r.next(2) == "to" && to
	if season {
		r.pos += 4
	}
	return named && (far || same) || season && !first
}

// hours reads "5 hours", "30 minutes" or "5 hours 30 minutes", and reports
// whether it did.
func (r *reader) hours() bool {
	start := r.pos
	for isNumber(r.next(0)) {
		if unit, _ := unitName(r.next(1)); unit != unitHour && unit != unitMinute {
			return false
		}
		r.pos += 2
	}
	return r.pos > start
}
