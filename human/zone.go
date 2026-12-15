// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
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
		if spelled, ok := spelling(name); ok {
			return spelled, true
		}
	}
	return "", false
}

// spelling returns name as the tz database spells it, and reports whether it is
// a zone. A file system that ignores case, such as macOS's, loads any
// spelling, which another system then rejects, so a name that loads takes the
// spelling of the zone files. On a system that minds case, a name that doesn't
// load is looked up in them in any case.
func spelling(name string) (string, bool) {
	if path.Clean(name) != name { // "us//eastern" loads, but isn't a name
		return "", false
	}
	if loads(name) {
		if spelled := zoneFile(name); spelled != "" {
			return spelled, true
		}
		return name, true // no zone files, or they are elsewhere
	}
	if caseBlind() {
		return "", false
	}
	spelled := zoneFile(name)
	return spelled, spelled != "" && loads(spelled)
}

// loads reports whether name is a zone, not a directory such as
// America/Argentina.
func loads(name string) bool {
	_, err := time.LoadLocation(name)
	return err == nil
}

// caseBlind reports whether the zone files are found in any case.
var caseBlind = sync.OnceValue(func() bool { return loads("utc") })

// zoneDir holds the system's tz database.
const zoneDir = "/usr/share/zoneinfo"

// zoneFile returns name as the system's tz database spells it, found in any
// case, or "" if it isn't there or can't be read. On a file system that ignores
// case, such as macOS's, LoadLocation takes any spelling, which another system
// then rejects.
func zoneFile(name string) string {
	parts := strings.Split(name, "/")
	for i, part := range parts {
		names, err := zoneNames(filepath.Join(zoneDir, filepath.Join(parts[:i]...)))
		if err != nil {
			return ""
		}
		at := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, part) })
		if at < 0 {
			return ""
		}
		parts[i] = names[at]
	}
	return strings.Join(parts, "/")
}

// zoneLists holds the names in each directory of zone files that has been
// read. A directory is read once per process, so a zone that an update of the
// zone files adds later isn't respelled until a restart; it still loads.
var zoneLists sync.Map // dir -> []string

// zoneNames returns the names in dir.
func zoneNames(dir string) ([]string, error) {
	if v, ok := zoneLists.Load(dir); ok {
		if names, ok := v.([]string); ok {
			return names, nil
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	zoneLists.Store(dir, names)
	return names, nil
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
	spelled, ok := spelling(name)
	if !ok { // without the zone files, a name needs the capitals it has there
		spelled, ok = spelling(capitalize(name))
	}
	if !ok {
		return unknownZone(r.text, span{start + eq, len(prefix) - eq})
	}
	r.zone = spelled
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
	case r.next(0) == wordUTC || r.next(0) == wordGMT:
		r.zone = strings.ToUpper(r.next(0))
		if !loads(r.zone) { // GMT is in the zone files; UTC is built in
			return unknownZone(r.text, r.words[r.pos].at)
		}
		r.pos++
		r.take("time")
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
		ok, err := r.shift(first)
		if err != nil {
			return err
		}
		if !ok {
			r.pos = mark
			return nil
		}
	}
}

// shift reads one shift, and reports whether it did. Only the ones behind the
// first can leave out from what the shift is. A city it names has to be a zone.
func (r *reader) shift(first bool) (bool, error) {
	r.take("and")
	same := r.take("the", "same", "as")
	if !same && !r.hours() {
		return false, nil
	}
	far := r.takeAny("behind", "ahead") != ""
	r.take("of")
	named, err := r.shiftZone()
	if err != nil {
		return false, err
	}
	_, from := monthNumber(r.next(1))
	_, to := monthNumber(r.next(3))
	season := r.next(0) == wordFrom && from && r.next(2) == "to" && to
	if season {
		r.pos += 4
	}
	return named && (far || same) || season && !first, nil
}

// shiftZone reads what a shift is from: UTC, GMT, the scheduler's time or a
// city, which has to be a zone. It reports whether there was one.
func (r *reader) shiftZone() (bool, error) {
	if r.takeAny(wordUTC, wordGMT) != "" || r.take("the", "scheduler's", "time") {
		return true, nil
	}
	n := r.cityWords()
	if n == 0 {
		return false, nil
	}
	_, ok := findZone(r.cityName(n))
	r.pos += n
	if !ok {
		return false, unknownZone(r.text, r.since(r.pos-n))
	}
	r.pos++ // "time"
	return true, nil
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
