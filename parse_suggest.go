// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// suggestion returns text that p accepts in place of the text e is about, or
// "" if no text is likely to be the one that was meant, or if the spec with it
// would be longer than MaxSpecLength.
func (p Parser) suggestion(e *ParseError) string {
	s := p.suggestText(e)
	if len(e.Spec)-len(e.Got)+len(s) > MaxSpecLength {
		return ""
	}
	return s
}

// suggestText returns the suggestion for e, whatever its length.
func (p Parser) suggestText(e *ParseError) string {
	switch {
	case e.Kind == ErrDescriptorUnknown:
		return p.suggestDescriptor(e.Got)
	case e.Kind == ErrDurationInvalid:
		return p.suggestDuration(e.Got)
	case e.Kind == ErrUnknownValue && e.names:
		return suggestName(e.Got, e.Field)
	default:
		return ""
	}
}

// The descriptors that suggestDescriptor compares a misspelling with.
var (
	plainDescriptors = []string{
		descriptorYearly, descriptorAnnually, descriptorMonthly, descriptorWeekly, descriptorDaily,
		descriptorMidnight, descriptorHourly, descriptorTriggered, descriptorManual, descriptorNone,
	}
	intervalDescriptors = []string{descriptorEvery, descriptorEveryAligned, descriptorEveryStart}
)

// suggestDescriptor returns the descriptor that differs least from text.
func (p Parser) suggestDescriptor(text string) string {
	keyword, duration, interval := strings.Cut(text, " ")
	keyword = strings.ToLower(keyword)
	known := plainDescriptors
	if interval {
		known = intervalDescriptors
	}
	best, least, tied := "", math.MaxInt, false
	for _, descriptor := range known {
		name := strings.TrimSpace(descriptor)
		d := editDistance(keyword, name)
		// A short name is near too many words: @noon is not @none.
		if limit := min(2, len(name)/4); d > limit {
			continue
		}
		if d <= least {
			best, least, tied = descriptor, d, d == least
		}
	}
	if best == "" || tied {
		return ""
	}
	if !interval {
		return best
	}
	if _, err := p.intervalSchedule(best + duration); err != nil {
		duration = p.suggestDuration(duration)
	}
	if duration == "" {
		return ""
	}
	return best + duration
}

// editDistance returns how many letters have to be added, removed, replaced
// or swapped with the next one to turn a into b.
func editDistance(a, b string) int {
	if len(a) > 2*len(b) {
		return len(a) // far apart, so skip the work
	}
	// Three rows of the table are enough: a swap looks two rows back.
	n := len(b) + 1
	buf := make([]int, 3*n)
	before, prev, row := buf[:n], buf[n:2*n], buf[2*n:]
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		row[0] = i
		for j := 1; j <= len(b); j++ {
			replace := prev[j-1]
			if a[i-1] != b[j-1] {
				replace++
			}
			row[j] = min(prev[j]+1, row[j-1]+1, replace)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], before[j-2]+1)
			}
		}
		before, prev, row = prev, row, before
	}
	return prev[len(b)]
}

// durationUnits has the length of each unit that suggestDuration reads.
var durationUnits = func() map[string]time.Duration {
	units := map[string]time.Duration{}
	for length, words := range map[time.Duration]string{
		time.Second:        "s sec secs second seconds",
		time.Minute:        "m min mins minute minutes",
		time.Hour:          "h hr hrs hour hours",
		24 * time.Hour:     "d day days",
		7 * 24 * time.Hour: "w week weeks",
	} {
		for word := range strings.FieldsSeq(words) {
			units[word] = length
		}
	}
	return units
}()

// suggestDuration returns text, a duration in words such as "5 minutes", as
// time.ParseDuration reads it. A unit without a number is one of it.
func (p Parser) suggestDuration(text string) string {
	const space = " ,"
	var total float64
	for rest := strings.ToLower(strings.Trim(text, space)); rest != ""; {
		var number, word string
		number, rest = cutLeading(rest, "0123456789.")
		word, rest = cutLeading(strings.TrimLeft(rest, " "), "abcdefghijklmnopqrstuvwxyz")
		rest = strings.TrimLeft(rest, space)
		if number == "" {
			number = "1"
		}
		n, err := strconv.ParseFloat(number, 64)
		if err != nil || durationUnits[word] == 0 {
			return ""
		}
		total += n * float64(durationUnits[word])
	}
	if total <= 0 || total >= math.MaxInt64 {
		return ""
	}
	// Rounded: 2.3 hours is 2h17m59.999999999s as a float.
	duration := time.Duration(math.Round(total))
	if duration < p.minEveryInterval && p.options&EveryRoundUp == 0 {
		return ""
	}
	// 1h30m0s reads better without its zeros.
	short := duration.String()
	if cut, ok := strings.CutSuffix(short, "m0s"); ok {
		short = cut + "m"
	}
	if cut, ok := strings.CutSuffix(short, "h0m"); ok {
		short = cut + "h"
	}
	return short
}

// cutLeading returns the characters of set that s starts with, and the rest.
func cutLeading(s, set string) (leading, rest string) {
	rest = strings.TrimLeft(s, set)
	return s[:len(s)-len(rest)], rest
}

// suggestName returns the name of the month or the day of the week that text
// is a longer form of, such as MON for MONDAY or SEP for Sept.
func suggestName(text, field string) string {
	var names []string
	if field == unitMonth {
		for m := time.January; m <= time.December; m++ {
			names = append(names, m.String())
		}
	} else {
		for d := time.Sunday; d <= time.Saturday; d++ {
			names = append(names, d.String())
		}
	}
	for _, name := range names {
		if len(text) > 3 && len(text) <= len(name) && strings.EqualFold(text, name[:len(text)]) {
			return strings.ToUpper(name[:3])
		}
	}
	return ""
}
