// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ParseOption represents configuration options for creating a parser.
// Most options specify which fields should be included, while others enable features.
// If a field is not included the parser will assume a default value.
// These options do not change the order fields are parsed in.
type ParseOption int

// ParseOption constants define which fields are included in parsing.
const (
	Second            ParseOption = 1 << iota // Seconds field, default 0
	SecondOptional                            // Optional seconds field, default 0
	Minute                                    // Minutes field, default 0
	Hour                                      // Hours field, default 0
	Dom                                       // Day of month field, default *
	Month                                     // Month field, default *
	Dow                                       // Day of week field, default *
	DowOptional                               // Optional day of week field, default *
	Descriptor                                // Allow descriptors such as @monthly, @weekly, etc.
	Year                                      // Year field, default * (any year)
	YearOptional                              // Optional year field, auto-detected by value >= 100
	Hash                                      // Allow Jenkins-style 'H' hash expressions for load distribution
	DowNth                                    // Allow #n syntax in DOW (e.g., FRI#3 for 3rd Friday)
	DowLast                                   // Allow #L syntax in DOW (e.g., FRI#L or FRIL for last Friday)
	DomL                                      // Allow L syntax in DOM (e.g., L for last day, L-3 for 3rd last day)
	DomW                                      // Allow W syntax in DOM (e.g., 15W for nearest weekday, LW for last weekday)
	DowOrDom                                  // Use legacy OR logic for DOW/DOM (default: AND)
	AlignEvery                                // Plain @every fires on the epoch grid, like @every_aligned (default: counts from start)
	LenientSteps                              // Accept steps at or above the range size (e.g. */60), as robfig/cron did
	StrictDays                                // Reject a day of month that occurs in none of the selected months (e.g. Feb 30)
	StepWildcard                              // With DowOrDom, a stepped star (*/2) in DOM or DOW still counts as a wildcard, as in Vixie cron
	EveryRoundUp                              // Round interval durations below the minimum up instead of rejecting them
	DSTSkip                                   // Skip times in a DST spring-forward gap instead of running them in the hour after it
	DowStepToSaturday                         // A day-of-week "N/step" runs up to Saturday (6) instead of Sunday as 7, as robfig/cron did
)

// Extended is a convenience flag that enables all extended cron syntax options:
// DowNth, DowLast, DomL, and DomW. This provides Quartz/Jenkins-style extensions.
//
// Example:
//
//	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor | cron.Extended)
//	// Now supports: FRI#3 (3rd Friday), MON#L (last Monday), L (last day), 15W (nearest weekday)
const Extended = DowNth | DowLast | DomL | DomW

// RobfigCompat is a convenience flag that enables all options needed to
// accept and schedule specs like robfig/cron/v3: DowOrDom, LenientSteps,
// EveryRoundUp, DSTSkip, and DowStepToSaturday. Use it when go-cron must agree with another
// system that still uses robfig/cron, such as the Kubernetes CronJob controller.
//
// Known differences from robfig/cron v3:
//   - The parser accepts specs robfig/cron rejects, for example 7 for
//     Sunday, wraparound ranges like 22-2, quoted TZ= values and go-cron-only
//     descriptors such as @triggered and @every_aligned. It rejects specs
//     longer than 1024 bytes, an empty TZ= value, a range that starts
//     with * or ? (such as *-5) and a field of commas only, which robfig/cron
//     accepts.
//   - EveryRoundUp rounds up to the parser's minimum @every interval, so
//     Parser.WithMinEveryInterval(time.Minute) turns "@every 30s" into 1m,
//     where robfig/cron keeps 30s, and Parser.WithMinEveryInterval(0) keeps
//     "@every 500ms", where robfig/cron rounds up to 1s.
//   - When a job has a single run in the hour repeated by a DST fall-back
//     (such as "30 1 * * *"), the Cron scheduler runs it once; robfig/cron
//     runs it twice. Next itself returns both times.
//
// Example:
//
//	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor | cron.RobfigCompat)
//	// Now "*/60 * * * *" parses, "0 0 13 * FRI" means "13th OR any Friday",
//	// "@every 500ms" rounds up to 1s, and a 02:30 job is skipped on spring-forward days.
const RobfigCompat = DowOrDom | LenientSteps | EveryRoundUp | DSTSkip | DowStepToSaturday

var places = []ParseOption{
	Second,
	Minute,
	Hour,
	Dom,
	Month,
	Dow,
	// Note: Year is NOT in places/defaults because it's handled separately
	// in the parse() function with special offset-based bitmask logic.
}

var defaults = []string{
	"0",
	"0",
	"0",
	"*",
	"*",
	"*",
}

// Parser is a custom cron expression parser that can be configured.
type Parser struct {
	options          ParseOption
	minEveryInterval time.Duration
	maxSearchYears   int
	cache            *sync.Map // optional cache: cacheKey -> cacheEntry
	hashKey          string    // key used for H (hash) expressions
}

// cacheKey identifies a cached parse result. Besides the spec it holds every
// parser setting that parse reads, because parsers derived from a cached
// parser (WithHashKey, WithSecondOptional, WithMinEveryInterval,
// WithMaxSearchYears) share its cache map.
type cacheKey struct {
	spec             string
	hashKey          string
	options          ParseOption
	minEveryInterval time.Duration
	maxSearchYears   int
}

// cacheKey returns the cache key for spec under this parser's settings.
// The hash key only matters for a spec with a hash expression; leaving it
// out otherwise keeps one entry per spec when every job parses with its own
// key. containsHashExpr is the check parse uses, so "THU" does not count.
func (p Parser) cacheKey(spec string) cacheKey {
	k := cacheKey{
		spec:             spec,
		options:          p.options,
		minEveryInterval: p.minEveryInterval,
		maxSearchYears:   p.maxSearchYears,
	}
	if containsHashExpr(strings.Fields(spec)) {
		k.hashKey = p.hashKey
	}
	return k
}

// cacheEntry holds a cached parse result.
type cacheEntry struct {
	schedule Schedule
	err      error
}

// errHashKeyRequired is returned for a spec with H and no hash key.
var errHashKeyRequired = errors.New("h expressions require a hash key: use ParseWithHashKey or WithHashKey")

// ErrNoFields is returned when no fields or Descriptor are configured.
var ErrNoFields = errors.New("at least one field or Descriptor must be configured")

// ErrMultipleOptionals is returned when more than one optional field is configured.
var ErrMultipleOptionals = errors.New("multiple optionals may not be configured")

// TryNewParser creates a Parser with custom options, returning an error if the
// configuration is invalid. This is the safe alternative to NewParser for cases
// where parser options come from runtime configuration rather than hardcoded values.
//
// Use TryNewParser when:
//   - Parser options come from config files, environment variables, or user input
//   - You want to handle configuration errors gracefully
//
// Use NewParser when:
//   - Parser options are hardcoded constants (invalid config = bug)
//   - You want to fail fast during initialization
//
// Returns ErrNoFields if no fields or Descriptor are configured.
// Returns ErrMultipleOptionals if more than one optional field is configured.
//
// Example:
//
//	// Safe parsing from config
//	opts := loadParserOptionsFromConfig()
//	parser, err := TryNewParser(opts)
//	if err != nil {
//	    return fmt.Errorf("invalid parser config: %w", err)
//	}
func TryNewParser(options ParseOption) (Parser, error) {
	// Count how many regular fields are configured
	fields := 0
	for _, place := range places {
		if options&place > 0 {
			fields++
		}
	}
	if fields == 0 && options&Descriptor == 0 {
		return Parser{}, ErrNoFields
	}

	optionals := 0
	if options&DowOptional > 0 {
		optionals++
	}
	if options&SecondOptional > 0 {
		optionals++
	}
	if optionals > 1 {
		return Parser{}, ErrMultipleOptionals
	}
	return Parser{
		options:          options,
		minEveryInterval: time.Second, // default minimum interval for @every
	}, nil
}

// NewParser creates a Parser with custom options.
//
// Deprecated: NewParser will change to return (Parser, error) in v2.0.
// Use [MustNewParser] for panic-on-error behavior (forward compatible),
// or [TryNewParser] for explicit error handling.
//
// It panics if more than one Optional is given, since it would be impossible to
// correctly infer which optional is provided or missing in general.
//
// Examples
//
//	// Standard parser without descriptors
//	specParser := NewParser(Minute | Hour | Dom | Month | Dow)
//	sched, err := specParser.Parse("0 0 15 */3 *")
//
//	// Same as above, just excludes time fields
//	specParser := NewParser(Dom | Month | Dow)
//	sched, err := specParser.Parse("15 */3 *")
//
//	// Same as above, just makes Dow optional
//	specParser := NewParser(Dom | Month | DowOptional)
//	sched, err := specParser.Parse("15 */3")
func NewParser(options ParseOption) Parser {
	p, err := TryNewParser(options)
	if err != nil {
		panic(err)
	}
	return p
}

// MustNewParser is like TryNewParser but panics if the options are invalid.
// This follows the Go convention of Must* functions for cases where failure
// indicates a programming error rather than a runtime condition.
//
// Use MustNewParser when:
//   - Parser options are hardcoded constants
//   - Invalid configuration is a bug that should fail fast
//
// Use TryNewParser when:
//   - Parser options come from config files, environment, or user input
//   - You want to handle configuration errors gracefully
//
// Note: In v2.0, NewParser will return (Parser, error) and MustNewParser
// will be the only panicking variant. Using MustNewParser now ensures
// forward compatibility with v2.0.
//
// Example:
//
//	// Panics if options are invalid (hardcoded, so invalid = bug)
//	var parser = cron.MustNewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
func MustNewParser(options ParseOption) Parser {
	p, err := TryNewParser(options)
	if err != nil {
		panic(err)
	}
	return p
}

// WithMinEveryInterval returns a new Parser with the specified minimum interval
// for @every expressions. This allows overriding the default 1-second minimum.
//
// Use 0 or negative values to disable the minimum check entirely.
// Use values larger than 1 second to enforce longer minimum intervals.
//
// Example:
//
//	// Allow sub-second intervals (for testing)
//	p := NewParser(Minute | Hour | Dom | Month | Dow | Descriptor).
//	    WithMinEveryInterval(100 * time.Millisecond)
//
//	// Enforce minimum 1-minute intervals (for rate limiting)
//	p := NewParser(Minute | Hour | Dom | Month | Dow | Descriptor).
//	    WithMinEveryInterval(time.Minute)
func (p Parser) WithMinEveryInterval(d time.Duration) Parser {
	p.minEveryInterval = d
	return p
}

// WithMaxSearchYears returns a new Parser with the specified maximum search years
// for finding the next schedule time. This limits how far into the future the
// Next() method will search before giving up and returning zero time.
//
// The default is 5 years. Values <= 0 will use the default.
//
// Use cases:
//   - Shorter limits for faster failure detection on invalid schedules
//   - Longer limits for rare schedules (e.g., "Friday the 13th in February")
//   - Testing scenarios that need predictable behavior
//
// Example:
//
//	// Allow searching up to 10 years for rare schedules
//	p := NewParser(Minute | Hour | Dom | Month | Dow | Descriptor).
//	    WithMaxSearchYears(10)
//
//	// Fail faster on invalid schedules (1 year max)
//	p := NewParser(Minute | Hour | Dom | Month | Dow | Descriptor).
//	    WithMaxSearchYears(1)
func (p Parser) WithMaxSearchYears(years int) Parser {
	p.maxSearchYears = years
	return p
}

// WithCache returns a new Parser with caching enabled for parsed schedules.
// When caching is enabled, repeated calls to Parse with the same spec string
// will return the cached result instead of re-parsing. Parsers derived from
// this one with WithHashKey, WithSecondOptional, WithMinEveryInterval or
// WithMaxSearchYears share the cache; each setting gets its own entries.
//
// Caching is particularly beneficial when:
//   - The same cron expressions are parsed repeatedly
//   - Multiple cron instances share the same parser
//   - Configuration is reloaded frequently
//
// The cache is thread-safe and grows unbounded. For applications with many
// unique spec strings, consider using a single shared parser instance.
//
// Example:
//
//	// Create a caching parser for improved performance
//	p := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor).
//	    WithCache()
//
//	// Subsequent parses of the same spec return cached results
//	sched1, _ := p.Parse("0 * * * *") // parsed
//	sched2, _ := p.Parse("0 * * * *") // cached (same reference)
func (p Parser) WithCache() Parser {
	p.cache = &sync.Map{}
	return p
}

// WithSecondOptional returns a new Parser configured to accept an optional seconds
// field as the first field. This allows the parser to accept both 5-field (standard)
// and 6-field (with seconds) expressions.
//
// When 5 fields are provided, the seconds field defaults to 0.
// When 6 fields are provided, the first field is interpreted as seconds.
//
// This method enables composable parser configuration when you need both
// SecondOptional and other parser customizations (like WithMinEveryInterval or
// WithMaxSearchYears).
//
// Example:
//
//	// Parser accepting optional seconds with custom minimum @every interval
//	p := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor).
//	    WithSecondOptional().
//	    WithMinEveryInterval(100 * time.Millisecond)
//
//	// Both expressions are valid:
//	sched1, _ := p.Parse("* * * * *")       // 5 fields, seconds=0
//	sched2, _ := p.Parse("30 * * * * *")    // 6 fields, seconds=30
func (p Parser) WithSecondOptional() Parser {
	p.options |= SecondOptional | Minute | Hour | Dom | Month | Dow
	return p
}

// WithHashKey returns a new Parser configured with a default hash key for
// Jenkins-style 'H' expressions. The hash key is used to deterministically
// distribute execution times across the allowed range.
//
// When a hash key is set, the Parse method can handle H expressions without
// requiring ParseWithHashKey to be called explicitly. On a Cron that uses this
// Parser directly, the key applies to unnamed jobs and a named job uses its name
// instead. A wrapper around Parser uses this key for named jobs too.
//
// Example:
//
//	// Parser with default hash key for all H expressions
//	p := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Hash).
//	    WithHashKey("my-service")
//
//	// H resolves based on "my-service" hash
//	sched, _ := p.Parse("H * * * *")
func (p Parser) WithHashKey(key string) Parser {
	p.hashKey = key
	return p
}

// MaxSpecLength is the maximum allowed length for a cron spec, in bytes.
// This limit prevents potential resource exhaustion from extremely long inputs.
const MaxSpecLength = 1024

// maxYearsPerField is the maximum number of years a year field can select.
// Every selected year is stored, so MaxSpecLength alone does not bound the cost
// of a spec: "1-2147483647" is short. All years up to 99999 fit below the limit.
const maxYearsPerField = 100000

// parseTimezone extracts and validates the timezone from a spec string.
// Matching single or double quotes around the timezone value are stripped
// (e.g., TZ="America/New_York" is treated as TZ=America/New_York).
// Returns the location, remaining spec string, and any error.
func parseTimezone(spec string) (*time.Location, string, error) {
	tzName, remaining, err := splitTimezone(spec)
	if err != nil {
		return nil, "", err
	}
	if tzName == "" {
		return time.Local, remaining, nil
	}

	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, "", zoneError(ErrTimeZoneUnknown, spec, tzName, fmt.Errorf("unknown time zone %q: %w", tzName, err))
	}

	if len(remaining) == 0 {
		return nil, "", newParseError(ErrFieldCount, "", fmt.Errorf("missing fields after timezone %q", tzName))
	}

	return loc, remaining, nil
}

// splitTimezone splits a TZ= or CRON_TZ= prefix off spec and checks the zone's
// name without loading the zone. tzName is "" when spec writes no zone.
func splitTimezone(spec string) (tzName, remaining string, err error) {
	if !strings.HasPrefix(spec, "TZ=") && !strings.HasPrefix(spec, "CRON_TZ=") {
		return "", spec, nil
	}

	i := strings.Index(spec, " ")
	if i == -1 {
		return "", "", newParseError(ErrFieldCount, "", fmt.Errorf("missing fields after timezone in spec %q", spec))
	}

	eq := strings.Index(spec, "=")
	tzName = spec[eq+1 : i]

	// Strip matching quotes — shell users habitually write TZ="America/New_York"
	// or TZ='UTC'. Only matching pairs are stripped; mismatched quotes are left
	// intact and will fail validation below.
	if len(tzName) >= 2 {
		if (tzName[0] == '"' && tzName[len(tzName)-1] == '"') ||
			(tzName[0] == '\'' && tzName[len(tzName)-1] == '\'') {
			tzName = tzName[1 : len(tzName)-1]
		}
	}

	if err := validateTimezone(tzName); err != nil {
		return "", "", zoneError(ErrTimeZoneInvalid, spec, tzName, fmt.Errorf("invalid timezone %q: %w", tzName, err))
	}

	return tzName, strings.TrimSpace(spec[i:]), nil
}

// zoneError returns the error for tzName, the time zone that spec writes.
func zoneError(kind ParseKindError, spec, tzName string, err error) error {
	e := newParseError(kind, tzName, err)
	start := strings.Index(spec, "=") + 1
	e.Offset = start + strings.Index(spec[start:], tzName)
	return e
}

// Parse returns a new crontab schedule representing the given spec.
// If the spec is not valid, the error is a *ParseErrors, which lists
// every error that Parse can find in it.
// It accepts crontab specs and features configured by NewParser.
//
// If caching is enabled via WithCache(), repeated calls with the same spec
// and the same parser settings (including the hash key) will return the
// cached result.
func (p Parser) Parse(spec string) (Schedule, error) {
	// Check cache first if enabled
	if p.cache != nil {
		if cached, ok := p.cache.Load(p.cacheKey(spec)); ok {
			if entry, ok := cached.(cacheEntry); ok {
				return entry.schedule, copyError(entry.err)
			}
		}
	}

	schedule, err := p.parse(spec)

	// Store in cache if enabled
	if p.cache != nil {
		p.cache.Store(p.cacheKey(spec), cacheEntry{schedule: schedule, err: copyError(err)})
	}

	return schedule, err
}

// ParseWithHashKey returns a new crontab schedule using the specified hash key
// for Jenkins-style 'H' expressions. The hash key is used to deterministically
// compute the offset for H fields, allowing different jobs to be distributed
// across the time range.
//
// This method must be used when the spec contains 'H' expressions and no
// default hash key was set via WithHashKey().
//
// Example:
//
//	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Hash)
//	// Each job runs at a different minute based on its name
//	sched1, _ := parser.ParseWithHashKey("H * * * *", "job-a")
//	sched2, _ := parser.ParseWithHashKey("H * * * *", "job-b")
func (p Parser) ParseWithHashKey(spec, hashKey string) (Schedule, error) {
	// Create a copy with the hash key set
	p.hashKey = hashKey
	return p.Parse(spec)
}

// parse is the internal parsing logic, called by Parse.
func (p Parser) parse(spec string) (Schedule, error) {
	if len(spec) == 0 {
		e := newParseError(ErrSpecEmpty, "", ErrEmptySpec)
		e.Offset = -1
		return nil, p.placeErrors(spec, []*ParseError{e})
	}
	if len(spec) > MaxSpecLength {
		e := newParseError(ErrSpecTooLong, spec[MaxSpecLength:], fmt.Errorf("spec too long: %d > %d", len(spec), MaxSpecLength))
		return nil, p.placeErrors(spec, appendErrors(nil, e, MaxSpecLength))
	}

	loc, descriptor, fields, yearField, err := p.specFields(spec)
	if err != nil {
		return nil, p.splitError(spec, err)
	}

	// Handle named schedules (descriptors), if configured
	if descriptor != "" {
		sched, err := p.parseDescriptor(descriptor, loc)
		if err != nil {
			base, _ := specTokens(spec)
			return nil, p.placeErrors(spec, appendErrors(nil, err, base))
		}
		return sched, nil
	}

	sched, errs := p.scheduleFields(fields, yearField)
	if len(errs) > 0 {
		return nil, p.placeErrors(spec, errs)
	}
	sched.Location = loc
	return sched, nil
}

// scheduleFields parses the six fields and the year. It returns the schedule,
// without its location, or every error in the fields; an error's Offset counts
// from the start of its field.
func (p Parser) scheduleFields(fields []string, yearField string) (*SpecSchedule, []*ParseError) {
	hashEnabled := p.options&Hash != 0
	errs := p.missingHashKey(fields)
	needsKey := len(errs) > 0

	field := func(i int, r bounds) uint64 {
		bits, err := getFieldWithHash(fields[i], p.fieldBounds(r), p.hashKey, hashEnabled)
		errs = appendFieldErrors(errs, err, fieldNames[i])
		return bits
	}
	s := &SpecSchedule{
		Second:         field(0, seconds),
		Minute:         field(1, minutes),
		Hour:           field(2, hours),
		MaxSearchYears: p.maxSearchYears,
		DowOrDom:       p.options&DowOrDom > 0,
		DSTSkip:        p.options&DSTSkip != 0,
	}

	// Parse year field if Year or YearOptional option is enabled
	var err error
	if p.options&(Year|YearOptional) != 0 && yearField != "" {
		s.Year, err = getYearField(yearField) // nil = wildcard (any year)
		errs = appendFieldErrors(errs, err, fieldYear)
	}

	before := len(errs)
	s.Month = field(4, months)

	// Parse DOM field with potential L/W constraints
	s.Dom, s.DomConstraints, err = p.parseDomField(fields[3], hashEnabled)
	errs = appendFieldErrors(errs, err, fieldNames[3])

	// Parse DOW field with potential #n/#L constraints
	s.Dow, s.DowConstraints, err = p.parseDowField(fields[5], hashEnabled)
	errs = appendFieldErrors(errs, err, fieldNames[5])

	// Vixie cron marks a day field as unrestricted whenever it starts with '*',
	// step or not, so "0 0 */2 * 1" is odd days that are also Mondays.
	// Without DowOrDom both day fields are ANDed anyway; setting the bit there
	// would only hide the AND-logic warning of AnalyzeSpec.
	if p.options&StepWildcard != 0 && s.DowOrDom {
		s.Dom |= wildcardBit(fields[3])
		s.Dow |= wildcardBit(fields[5])
	}

	// Days that could not be read, or that a missing hash key would choose,
	// are not known to be wrong together.
	if p.options&StrictDays != 0 && len(errs) == before && (!needsKey || !containsHashExpr(fields[3:])) {
		errs = appendFieldErrors(errs, neverOccurs(s, fields), fieldNames[3])
	}
	return s, errs
}

// neverOccurs returns the error for a schedule whose days never occur in its
// months.
func neverOccurs(s *SpecSchedule, fields []string) error {
	if !dayNeverMatches(s.Dom, s.Month, s.Dow, s.DomConstraints, s.DowOrDom) {
		return nil
	}
	e := newParseError(ErrNeverOccurs, fields[3], fmt.Errorf("day of month %q never occurs in month %q", fields[3], fields[4]))
	e.Month = fields[4]
	return e
}

// missingHashKey returns the error for the first hash expression in fields if
// p takes them but has no hash key.
func (p Parser) missingHashKey(fields []string) []*ParseError {
	if p.options&Hash == 0 || p.hashKey != "" || !containsHashExpr(fields) {
		return nil
	}
	for i, f := range fields {
		pos := 0
		for item := range strings.SplitSeq(f, ",") {
			if isHashItem(item) {
				e := newParseError(ErrHashKeyRequired, item, errHashKeyRequired)
				e.Field, e.Offset = fieldNames[i], pos
				return []*ParseError{e}
			}
			pos += len(item) + 1
		}
	}
	return nil
}

// splitError returns the error for a spec that specFields rejects with err.
// When the number of fields is wrong, it checks the fields that are there.
func (p Parser) splitError(spec string, err error) error {
	e, ok := errors.AsType[*ParseError](err)
	if !ok {
		return err // about the parser's options, not the spec
	}
	switch e.Kind {
	case ErrFieldCount:
		p.countFields(spec, e)
	case ErrYearNotRecognized, ErrOutOfRange: // about the last field
	default:
		return p.placeErrors(spec, []*ParseError{e})
	}

	_, tokens := specTokens(spec)
	fields := slices.Clone(defaults)
	for i, place := range p.tokenPlaces(tokens) {
		fields[place] = tokens[i]
	}
	p.options &^= StrictDays // the fields may be in the wrong places
	_, errs := p.scheduleFields(fields, "")
	return p.placeErrors(spec, append(errs, e))
}

// countFields fills in e, the error for a spec with the wrong number of fields:
// the numbers, and the extra fields or the end of the spec as its text.
func (p Parser) countFields(spec string, e *ParseError) {
	base, tokens := specTokens(spec)
	e.Found = len(tokens)
	e.Min, e.Max = p.fieldLimits()
	if e.Max == 0 && p.options&Descriptor == 0 {
		e.Options = []string{optDescriptor}
	}
	e.Offset = len(spec)
	if e.Found > e.Max {
		e.Offset = base + offsets(spec[base:], tokens)[e.Max]
		e.Got = strings.TrimSpace(spec[e.Offset:])
		e.Len = len(e.Got)
	}
}

// specFields splits spec the way parse reads it, so the parser and
// DescribeSpec see the same fields. It strips the time zone, then returns a
// descriptor ("@daily", "@every 1h") as written, or the six fields second to
// day of week with omitted fields filled in, and the year field text, or ""
// when spec wrote none.
func (p Parser) specFields(spec string) (loc *time.Location, descriptor string, fields []string, yearField string, err error) {
	loc, spec, err = parseTimezone(spec)
	if err != nil {
		return nil, "", nil, "", err
	}
	descriptor, fields, yearField, err = p.splitFields(spec)
	if err != nil {
		return nil, "", nil, "", err
	}
	return loc, descriptor, fields, yearField, nil
}

// splitFields splits spec, its zone already stripped, as specFields does.
func (p Parser) splitFields(spec string) (descriptor string, fields []string, yearField string, err error) {
	if strings.HasPrefix(spec, "@") {
		return spec, nil, "", nil
	}

	// Extract year field if Year or YearOptional option is enabled (it's always the last field)
	fields, yearField, err = p.handleYearExtraction(strings.Fields(spec))
	if err != nil {
		return "", nil, "", err
	}

	// Validate & fill in any omitted or optional fields (excluding Year)
	// Use options without Year/YearOptional flags for normalizeFields since Year is handled separately
	fields, err = normalizeFields(fields, p.options&^Year&^YearOptional)
	if err != nil {
		return "", nil, "", err
	}
	return "", fields, yearField, nil
}

// fieldLimits returns the fewest and the most fields p accepts in a spec,
// counting the year.
func (p Parser) fieldLimits() (least, most int) {
	options, optionals, _ := processOptionalFlags(p.options)
	most = countConfiguredFields(options)
	least = most - optionals
	switch {
	case p.options&Year != 0:
		return least + 1, most + 1
	case p.options&YearOptional != 0:
		return least, most + 1
	default:
		return least, most
	}
}

// fieldBounds returns r adjusted for the parser options that relax range validation.
func (p Parser) fieldBounds(r bounds) bounds {
	r.lenientSteps = p.options&LenientSteps != 0
	return r
}

// dowBounds returns the day-of-week bounds adjusted for the parser options.
func (p Parser) dowBounds() bounds {
	r := p.fieldBounds(dow)
	if p.options&DowStepToSaturday != 0 {
		r.stepEnd = 6
	}
	return r
}

// maxDaysInMonth is the most days each month can have, counting February's leap day.
var maxDaysInMonth = [13]uint{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// dayNeverMatches reports whether a schedule can never match a day: none of its
// days of month exist in any of its months, and day-of-week can't stand in for
// them because the two fields are ANDed. The year field is not considered, so
// Feb 29 is accepted even when no selected year is a leap year.
func dayNeverMatches(dom, month, dow uint64, domConstraints []DomConstraint, dowOrDom bool) bool {
	if len(domConstraints) > 0 {
		return false
	}
	if dowOrDom && dom&starBit == 0 && dow&starBit == 0 {
		return false // OR logic: day-of-week alone can match
	}
	for m := uint(1); m <= 12; m++ {
		if month&(1<<m) == 0 {
			continue
		}
		for d := uint(1); d <= maxDaysInMonth[m]; d++ {
			if dom&(1<<d) != 0 {
				return false
			}
		}
	}
	return true
}

// wildcardBit returns starBit if field starts with a wildcard ('*' or '?').
func wildcardBit(field string) uint64 {
	if strings.HasPrefix(field, "*") || strings.HasPrefix(field, "?") {
		return starBit
	}
	return 0
}

// parseDomField parses the day-of-month field, handling extended L/W syntax if enabled.
func (p Parser) parseDomField(fieldStr string, hashEnabled bool) (uint64, []DomConstraint, error) {
	allowL := p.options&DomL != 0
	allowW := p.options&DomW != 0
	if strings.ContainsAny(fieldStr, "LlWw") {
		return getDomFieldWithConstraints(fieldStr, p.fieldBounds(dom), allowL, allowW, p.hashKey, hashEnabled)
	}
	bits, err := getFieldWithHash(fieldStr, p.fieldBounds(dom), p.hashKey, hashEnabled)
	return bits, nil, err
}

// parseDowField parses the day-of-week field, handling extended #n/#L syntax if enabled.
func (p Parser) parseDowField(fieldStr string, hashEnabled bool) (uint64, []DowConstraint, error) {
	allowNth := p.options&DowNth != 0
	allowLast := p.options&DowLast != 0
	if strings.ContainsAny(fieldStr, "#Ll") { // no weekday name has an L
		bits, constraints, err := getDowFieldWithConstraints(fieldStr, p.dowBounds(), allowNth, allowLast, p.hashKey, hashEnabled)
		return NormalizeDOW(bits), constraints, err
	}
	bits, err := getFieldWithHash(fieldStr, p.dowBounds(), p.hashKey, hashEnabled)
	return NormalizeDOW(bits), nil, err
}

// containsHashExpr reports whether any field contains a hash expression.
// It checks HasPrefix on each comma-separated part rather than Contains on the
// whole field, because named fields like day-of-week names (e.g. "THU") contain "H"
// but are not hash expressions. Hash expressions always start with "H" (e.g. H, H/5, H(0-30)).
func containsHashExpr(fields []string) bool {
	for _, f := range fields {
		for part := range strings.SplitSeq(f, ",") {
			if strings.HasPrefix(part, "H") {
				return true
			}
		}
	}
	return false
}

// isHashItem reports whether item has the form of a hash expression: H or
// H(...), with or without a step.
func isHashItem(item string) bool {
	item, _, _ = strings.Cut(item, "/")
	return item == "H" || strings.HasPrefix(item, "H(") && strings.HasSuffix(item, ")")
}

// hashOptionError returns the error for a hash expression without the Hash option.
func hashOptionError(item string) *ParseError {
	return optionError(item, "Hash", errors.New("h expressions require hash option to be enabled"))
}

// normalizeFields takes a subset set of the time fields and returns the full set
// with defaults (zeroes) populated for unset fields.
//
// As part of performing this function, it also validates that the provided
// fields are compatible with the configured options.

// processOptionalFlags validates and processes optional field flags.
// Returns updated options with optional fields enabled, count of optionals, and any error.
func processOptionalFlags(options ParseOption) (ParseOption, int, error) {
	optionals := 0
	if options&SecondOptional > 0 {
		options |= Second
		optionals++
	}
	if options&DowOptional > 0 {
		options |= Dow
		optionals++
	}
	if optionals > 1 {
		return 0, 0, errors.New("multiple optionals may not be configured")
	}
	return options, optionals, nil
}

// countConfiguredFields returns the number of fields configured in options.
func countConfiguredFields(options ParseOption) int {
	count := 0
	for _, place := range places {
		if options&place > 0 {
			count++
		}
	}
	return count
}

func normalizeFields(fields []string, options ParseOption) ([]string, error) {
	options, optionals, err := processOptionalFlags(options)
	if err != nil {
		return nil, err
	}

	maxFields := countConfiguredFields(options)
	minFields := maxFields - optionals

	// Validate number of fields
	if count := len(fields); count < minFields || count > maxFields {
		if minFields == maxFields {
			return nil, newParseError(ErrFieldCount, "", fmt.Errorf("expected exactly %d fields, found %d: %s", minFields, count, fields))
		}
		return nil, newParseError(ErrFieldCount, "", fmt.Errorf("expected %d to %d fields, found %d: %s", minFields, maxFields, count, fields))
	}

	// Populate the optional field if not provided
	if minFields < maxFields && len(fields) == minFields {
		switch {
		case options&DowOptional > 0:
			fields = append(fields, defaults[5])
		case options&SecondOptional > 0:
			fields = append([]string{defaults[0]}, fields...)
		default:
			return nil, errors.New("unknown optional field")
		}
	}

	// Populate all fields not part of options with their defaults
	n := 0
	expandedFields := make([]string, len(places))
	copy(expandedFields, defaults)
	for i, place := range places {
		if options&place > 0 {
			expandedFields[i] = fields[n]
			n++
		}
	}
	return expandedFields, nil
}

// extractYearField extracts the year field from the fields slice when Year option is enabled.
// Returns the remaining fields (without year), the year field string, and any error.
// Handles SecondOptional + Year ambiguity by preferring seconds over year constraint;
// the year field string is then "", as no year was written.
func extractYearField(fields []string, options ParseOption) (remainingFields []string, yearField string, err error) {
	nonYearOptions := options &^ Year

	// Process optional flags to convert SecondOptional->Second, DowOptional->Dow
	// This ensures countConfiguredFields counts them correctly
	processedOptions, optionals, err := processOptionalFlags(nonYearOptions)
	if err != nil {
		return nil, "", err
	}
	maxNonYearFields := countConfiguredFields(processedOptions)
	minNonYearFields := maxNonYearFields - optionals

	// Year field is required when Year option is set
	// Total fields = non-year fields + 1 (for year)
	if len(fields) < minNonYearFields+1 || len(fields) > maxNonYearFields+1 {
		return nil, "", newParseError(ErrFieldCount, "", fmt.Errorf("expected %d to %d fields with year, found %d: %s",
			minNonYearFields+1, maxNonYearFields+1, len(fields), fields))
	}

	// Handle SecondOptional + Year ambiguity
	if nonYearOptions&SecondOptional > 0 && len(fields) == minNonYearFields+1 {
		return extractYearFieldAmbiguous(fields)
	}

	// Unambiguous case: extract year (last field)
	yearField = fields[len(fields)-1]
	return fields[:len(fields)-1], yearField, nil
}

// extractYearFieldAmbiguous handles the case where SecondOptional + Year are both enabled
// and we have an ambiguous field count. Strategy: prefer seconds over year constraint.
// If last field looks like a year (>= 100), treat it as year; otherwise treat as seconds.
func extractYearFieldAmbiguous(fields []string) (remainingFields []string, yearField string, err error) {
	lastField := fields[len(fields)-1]
	if !looksLikeYear(lastField) {
		// Treat as [sec min hour dom month dow] with no year written
		return fields, "", nil // any year, keep all fields
	}
	// Last field looks like a year, extract it
	return fields[:len(fields)-1], lastField, nil
}

// handleYearExtraction routes to the appropriate year extraction logic based on parser options.
func (p Parser) handleYearExtraction(fields []string) (remainingFields []string, yearField string, err error) {
	if p.options&Year > 0 {
		return extractYearField(fields, p.options)
	}
	if p.options&YearOptional > 0 {
		return extractOptionalYearField(fields, p.options)
	}
	return fields, "", nil
}

// extractOptionalYearField handles the YearOptional case where the year field is auto-detected.
// The year is only extracted if the last field looks like a year (contains a value >= 100).
// This allows both standard 5-field cron and 6-field cron with year to be parsed.
func extractOptionalYearField(fields []string, options ParseOption) (remainingFields []string, yearField string, err error) {
	// Remove YearOptional from options for field counting
	nonYearOptions := options &^ YearOptional

	// Process optional flags to get field count range
	processedOptions, optionals, err := processOptionalFlags(nonYearOptions)
	if err != nil {
		return nil, "", err
	}
	maxNonYearFields := countConfiguredFields(processedOptions)
	minNonYearFields := maxNonYearFields - optionals

	// Accept expressions with or without year field
	// minNonYearFields to maxNonYearFields+1 (the +1 is for optional year)
	if len(fields) < minNonYearFields || len(fields) > maxNonYearFields+1 {
		return nil, "", newParseError(ErrFieldCount, "", fmt.Errorf("expected %d to %d fields, found %d: %s",
			minNonYearFields, maxNonYearFields+1, len(fields), fields))
	}

	// If we have more fields than max non-year fields, the last one must be year
	if len(fields) > maxNonYearFields {
		lastField := fields[len(fields)-1]
		if !looksLikeYear(lastField) {
			e := newParseError(ErrYearNotRecognized, lastField,
				fmt.Errorf("last field %q does not appear to be a year (expected value >= %d)", lastField, minWrittenYear))
			e.Field = fieldYear
			if _, err := mustParseInt(lastField); errors.Is(err, ErrOutOfRange) { // too large for an int
				e.Kind, e.Min, e.Max = ErrOutOfRange, minWrittenYear, YearMax
			}
			return nil, "", e
		}
		return fields[:len(fields)-1], lastField, nil
	}

	// We have minNonYearFields to maxNonYearFields
	// Check if last field looks like a year
	if len(fields) > 0 {
		lastField := fields[len(fields)-1]
		if looksLikeYear(lastField) && len(fields) > minNonYearFields {
			// Last field looks like year and we have enough fields to spare one
			return fields[:len(fields)-1], lastField, nil
		}
	}

	// No year field written: any year
	return fields, "", nil
}

var standardParser = NewParser(
	Minute | Hour | Dom | Month | Dow | Descriptor,
)

// StandardParser returns a copy of the standard parser used by ParseStandard.
// This can be used as a base for creating custom parsers with modified settings.
//
// Example:
//
//	// Create parser allowing sub-second @every intervals
//	p := StandardParser().WithMinEveryInterval(0)
//	c := cron.New(cron.WithParser(p))
func StandardParser() Parser {
	return standardParser
}

// fullParser is a pre-configured parser that accepts all cron syntax variants.
var fullParser = NewParser(
	SecondOptional | Minute | Hour | Dom | Month | Dow |
		YearOptional | Descriptor | Extended | Hash,
)

// FullParser returns a parser that accepts all cron syntax variants including
// optional seconds, year field, descriptors, hash expressions, and extended
// day-of-month/day-of-week syntax.
//
// This parser supports:
//   - Standard 5-field cron: minute, hour, day-of-month, month, day-of-week
//   - Optional seconds prefix (6 fields): second, minute, hour, dom, month, dow
//   - Optional year suffix (7 fields with seconds, 6 without)
//   - Descriptors: @yearly, @monthly, @weekly, @daily, @hourly, @every <duration>,
//     @every_aligned <duration>, @every_start <duration>, @triggered
//   - Hash expressions: H for load-distributed scheduling
//   - Extended syntax: FRI#3 (3rd Friday), MON#L (last Monday), L (last day), 15W (nearest weekday)
//
// Example:
//
//	c := cron.New(cron.WithParser(cron.FullParser()))
//	c.AddFunc("0 30 14 25 12 2025", myFunc) // Run at 14:30 on Dec 25, 2025
//	c.AddFunc("0 0 0 1 1 * 2030", myFunc)   // Run at midnight on Jan 1, 2030
func FullParser() Parser {
	return fullParser
}

// ParseStandard returns a new crontab schedule representing the given
// standardSpec (https://en.wikipedia.org/wiki/Cron). It requires 5 entries
// representing: minute, hour, day of month, month and day of week, in that
// order. If the spec is not valid, the error is a *ParseErrors, which lists
// every error that ParseStandard can find in it.
//
// It accepts
//   - Standard crontab specs, e.g. "* * * * ?"
//   - Descriptors, e.g. "@midnight", "@every 1h30m"
func ParseStandard(standardSpec string) (Schedule, error) {
	return standardParser.Parse(standardSpec)
}

// getYearField parses a year field and returns a set of valid years.
// Returns nil for wildcards (* or ?), meaning any year is valid.
// Supports single years, ranges (2024-2030), steps (2020-2030/2), and lists (2025,2030,2050).
func getYearField(field string) (map[int]struct{}, error) {
	if field == "*" || field == "?" {
		return nil, nil // nil = wildcard (any year)
	}

	yearSet := make(map[int]struct{})
	var selected uint
	err := eachItem(field, years.name, true, func(item string) error {
		start, end, step, err := parseYearRange(item)
		if err != nil {
			return err
		}
		selected += (end-start)/step + 1
		if selected <= maxYearsPerField {
			for y := start; y <= end; y += step {
				yearSet[int(y)] = struct{}{} // #nosec G115 -- bounds checked against MaxInt32
			}
		}
		return nil
	})
	if selected > maxYearsPerField {
		err = joinErrors(appendErrors(appendErrors(nil, errTooManyYears(field), 0), err, 0))
	}
	if err != nil {
		return nil, err
	}
	return yearSet, nil
}

// splitList splits a field into the items of its comma-separated list.
// Empty items are dropped, so "1,,5" is 1 and 5, but a field without any item,
// such as ",", is an error: it would select no values and never run.
func splitList(field, name string) ([]string, error) {
	items := strings.FieldsFunc(field, func(r rune) bool { return r == ',' })
	if len(items) == 0 {
		return nil, newParseError(ErrEmptyItem, field, fmt.Errorf("%s field has no values: %q", name, field))
	}
	return items, nil
}

// errTooManyYears returns the error for a year field above maxYearsPerField.
// It quotes the part of the field that exceeds the limit.
func errTooManyYears(part string) error {
	return newParseError(ErrTooManyValues, part, fmt.Errorf("year field selects more than %d years: %q", maxYearsPerField, part))
}

// computeHash returns a deterministic hash value from a key.
// Uses FNV-1a which provides good distribution for string keys.
func computeHash(key string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key)) // hash.Hash.Write never returns an error
	return h.Sum64()
}

// getFieldWithHash returns an Int with the bits set representing all of the times that
// the field represents or error parsing field value. It handles H (hash) expressions
// when hashKey is provided.
func getFieldWithHash(field string, r bounds, hashKey string, hashEnabled bool) (uint64, error) {
	var bits uint64
	err := eachItem(field, r.name, hashEnabled, func(item string) error {
		bit, err := getRangeWithHash(item, r, hashKey, hashEnabled)
		bits |= bit
		return err
	})
	return bits, err
}

// getYearRange parses a single year range expression and returns a slice of years.
// Supports single years, ranges (2024-2030), and steps (2020-2030/2).
// It returns an error, before it allocates, if expr selects more than
// maxYearsPerField years.
func getYearRange(expr string) ([]int, error) {
	start, end, step, err := parseYearRange(expr)
	if err != nil {
		return nil, err
	}
	// Conversion is safe: end is at most years.max (MaxInt32).
	result := make([]int, 0, (end-start)/step+1)
	for y := start; y <= end; y += step {
		result = append(result, int(y)) // #nosec G115 -- bounds checked against MaxInt32
	}
	return result, nil
}

// parseYearRange parses a single year range expression for getYearRange. It
// returns every error in expr.
func parseYearRange(expr string) (start, end, step uint, err error) {
	rangeAndStep := strings.Split(expr, "/")
	start, end, err = parseYearBounds(rangeAndStep[0], expr)
	errs := appendErrors(nil, err, 0)

	step = 1
	switch len(rangeAndStep) {
	case 1:
	case 2:
		step, err = parseStep(rangeAndStep[1], expr, anyStep, "step of range must be a positive number")
		errs = appendErrors(errs, err, len(rangeAndStep[0])+1)
	default:
		errs = slices.Insert(errs, 0, tooManySlashes(expr))
	}
	if len(errs) == 0 && (end-start)/step >= maxYearsPerField {
		errs = appendErrors(errs, errTooManyYears(expr), 0)
	}
	return start, end, step, joinErrors(errs)
}

// parseYearBounds parses the years that text in expr gives: one, or the first
// and the last.
func parseYearBounds(text, expr string) (start, end uint, err error) {
	lowAndHigh := strings.Split(text, "-")
	if len(lowAndHigh) == 1 {
		start, err = parseYear(text, "", expr)
		return start, start, err
	}
	start, err = parseYear(lowAndHigh[0], partStart, expr)
	errs := appendErrors(nil, err, 0)
	if len(lowAndHigh) > 2 {
		return 0, 0, joinErrors(slices.Insert(errs, 0, tooManyHyphens(text, expr)))
	}
	end, err = parseYear(lowAndHigh[1], partEnd, expr)
	errs = appendErrors(errs, err, len(lowAndHigh[0])+1)
	if len(errs) == 0 && start > end {
		errs = append(errs, reversedRange(start, end, expr))
	}
	return start, end, joinErrors(errs)
}

// parseYear parses text, a year in expr.
func parseYear(text, part, expr string) (uint, error) {
	year, err := mustParseInt(text)
	switch {
	case err != nil:
	case year < years.min:
		err = newParseError(ErrOutOfRange, text, fmt.Errorf("year (%d) below minimum (%d): %q", year, years.min, expr))
	case year > years.max:
		err = newParseError(ErrOutOfRange, text, fmt.Errorf("year (%d) above maximum (%d): %q", year, years.max, expr))
	default:
		return year, nil
	}
	return 0, withLimits(err, part, years.min, years.max)
}

// anyStep is the range size that gives a step no upper limit.
const anyStep = uint(math.MaxInt) + 1

// parseStep parses text, the step of expr, for a range of rangeSize values.
// notPositive is the cause for a step of 0.
func parseStep(text, expr string, rangeSize uint, notPositive string) (uint, error) {
	step, err := mustParseInt(text)
	most := max(rangeSize-1, 1)
	e, unreadable := errors.AsType[*ParseError](err)
	switch {
	case unreadable && e.Kind == ErrOutOfRange: // too large for an int
		e.Kind = ErrStepTooLarge
	case unreadable:
	case step == 0:
		err = newParseError(ErrStepNotPositive, text, fmt.Errorf("%s: %q", notPositive, expr))
	case step > most:
		err = newParseError(ErrStepTooLarge, text, fmt.Errorf("step (%d) must be less than range size (%d): %q", step, rangeSize, expr))
	default:
		return step, nil
	}
	if rangeSize == anyStep {
		most = 0
	}
	return 0, withLimits(err, partStep, 1, most)
}

// tooManyHyphens returns the error for text, a range in expr with more than
// one hyphen.
func tooManyHyphens(text, expr string) *ParseError {
	return newParseError(ErrExtraSeparator, text, fmt.Errorf("too many hyphens: %q", expr))
}

// tooManySlashes returns the error for an item with more than one slash.
func tooManySlashes(expr string) *ParseError {
	return newParseError(ErrExtraSeparator, expr, fmt.Errorf("too many slashes: %q", expr))
}

// reversedRange returns the error for a range that ends before it starts.
func reversedRange(start, end uint, expr string) *ParseError {
	return newParseError(ErrReversedRange, expr, fmt.Errorf("beginning of range (%d) beyond end of range (%d): %q", start, end, expr))
}

// getDowFieldWithConstraints parses a DOW field that may contain #n/#L
// expressions, or dL, the same as d#L. It splits the field by comma and for
// each part:
//   - If it contains # or is dL, parses it as a DowConstraint (nth occurrence or last)
//   - Otherwise, parses it as a normal bitmask expression
//
// Returns the combined bitmask for normal expressions, the list of constraints,
// and any parsing error.
//
// Examples:
//   - "FRI#3" → constraint for 3rd Friday
//   - "FRI#L" or "FRIL" → constraint for last Friday
//   - "MON,FRI#3,SUN#L" → Monday bitmask + 3rd Friday constraint + last Sunday constraint
func getDowFieldWithConstraints(field string, r bounds, allowNth, allowLast bool, hashKey string, hashEnabled bool) (uint64, []DowConstraint, error) {
	var bits uint64
	var constraints []DowConstraint

	err := eachItem(field, r.name, hashEnabled, func(item string) error {
		if day, occurrence, ok := cutDowOccurrence(item); ok {
			// Parse as #n or #L constraint
			constraint, err := parseDowConstraint(item, day, occurrence, r, allowNth, allowLast)
			constraints = append(constraints, constraint)
			return err
		}
		// Parse as normal bitmask expression
		bit, err := getRangeWithHash(item, r, hashKey, hashEnabled)
		bits |= bit
		return err
	})
	return bits, constraints, err
}

// cutDowOccurrence splits item, a day-of-week item, into the weekday and the
// occurrence, "#n", "#L" or "L": dL, a number or a three-letter name followed
// by L, is d#L without the '#'. ok is false for any other
// item: a range, a step or text after L stay plain items and their errors.
func cutDowOccurrence(item string) (day, occurrence string, ok bool) {
	if day, _, ok = strings.Cut(item, "#"); ok {
		return day, item[len(day):], true
	}
	day, ok = strings.CutSuffix(item, "L")
	if !ok {
		day, ok = strings.CutSuffix(item, "l")
	}
	if !ok {
		return "", "", false
	}
	if _, named := dow.names[strings.ToLower(day)]; !named && !isInt(day) {
		return "", "", false
	}
	return day, item[len(day):], true
}

// parseDowConstraint parses a single #n or #L expression (e.g., "FRI#3" or
// "5#L"), or dL ("5L"). day and occurrence are its parts from cutDowOccurrence.
func parseDowConstraint(expr, day, occurrence string, r bounds, allowNth, allowLast bool) (DowConstraint, error) {
	weekday, err := parseWeekday(day, expr, r)
	errs := appendErrors(nil, err, 0)

	// Parse occurrence (L for last, or 1-5 for nth)
	nthPart := strings.TrimPrefix(occurrence, "#")
	hash := len(nthPart) < len(occurrence)
	last := strings.EqualFold(nthPart, "L")
	n := -1 // -1 indicates "last occurrence"
	switch {
	case last && !hash && !allowLast:
		errs = append(errs, optionError(expr, optDowLast, fmt.Errorf("dL syntax requires DowLast option: %q", expr)))
	case !allowNth && !allowLast && (last || isInt(nthPart)):
		option := optDowNth
		if last {
			option = optDowLast
		}
		errs = append(errs, optionError(expr, option, errors.New("#n/#L syntax requires DowNth or DowLast option to be enabled")))
	case last && !allowLast:
		errs = append(errs, optionError(expr, optDowLast, fmt.Errorf("#L syntax requires DowLast option: %q", expr)))
	case last:
	case !allowNth && isInt(nthPart):
		errs = append(errs, optionError(expr, optDowNth, fmt.Errorf("#n syntax requires DowNth option: %q", expr)))
	default:
		n, err = parseOccurrence(nthPart, expr)
		errs = appendErrors(errs, err, len(day)+1)
	}

	// Normalize weekday 7 (Sunday as 7) to 0 (Sunday as 0) for consistency with time.Weekday()
	// #nosec G115 -- weekday is validated to be in range [0,7] and normalized to [0,6]
	return DowConstraint{Weekday: int(weekday % 7), N: n}, joinErrors(errs)
}

// parseWeekday parses text, the weekday of a #n or #L expression: a number
// 0-7 or a name like FRI.
func parseWeekday(text, expr string, r bounds) (uint, error) {
	weekday, err := parseIntOrName(text, r.names)
	switch {
	case text == "":
		err = newParseError(ErrMissingPart, "", fmt.Errorf("missing weekday before '#' in %q", expr))
	case err != nil:
		err = withCause(err, "invalid weekday", expr)
	case weekday < r.min || weekday > r.max:
		e := newParseError(ErrOutOfRange, text, fmt.Errorf("weekday %d out of range [%d,%d] in %q", weekday, r.min, r.max, expr))
		e.names = true
		err = e
	default:
		return weekday, nil
	}
	return 0, withLimits(err, partWeekday, r.min, r.max)
}

// parseOccurrence parses text, the occurrence number of a #n expression.
func parseOccurrence(text, expr string) (int, error) {
	nth, err := mustParseInt(text)
	switch {
	case text == "":
		err = newParseError(ErrMissingPart, "", fmt.Errorf("missing occurrence after '#' in %q", expr))
	case err != nil:
		err = withCause(err, "invalid occurrence number", expr)
	case nth < 1 || nth > 5:
		err = newParseError(ErrOutOfRange, text, fmt.Errorf("occurrence must be 1-5, got %d in %q", nth, expr))
	default:
		return int(nth), nil // #nosec G115 -- at most 5
	}
	return 0, withLimits(err, partOccurrence, 1, 5)
}

// getDomFieldWithConstraints parses a DOM field that may contain L, L-n, nW, or LW expressions.
// It splits the field by comma and for each part:
//   - If it's "L" or "L-n", parses it as a DomConstraint (last day or offset from last)
//   - If it's "LW", parses it as a DomConstraint (last weekday of month)
//   - If it's "nW", parses it as a DomConstraint (nearest weekday to nth)
//   - Otherwise, parses it as a normal bitmask expression
//
// Returns the combined bitmask for normal expressions, the list of constraints,
// and any parsing error.
//
// Examples:
//   - "L" → constraint for last day of month
//   - "L-3" → constraint for 3rd from last day
//   - "15W" → constraint for nearest weekday to 15th
//   - "LW" → constraint for last weekday of month
//   - "1,15,L" → 1st and 15th bitmask + last day constraint
func getDomFieldWithConstraints(field string, r bounds, allowL, allowW bool, hashKey string, hashEnabled bool) (uint64, []DomConstraint, error) {
	var bits uint64
	var constraints []DomConstraint

	err := eachItem(field, r.name, hashEnabled, func(item string) error {
		constraint, special, err := parseDomConstraint(item, allowL, allowW)
		if special {
			constraints = append(constraints, constraint)
			return err
		}
		// Parse as normal bitmask expression
		bit, err := getRangeWithHash(item, r, hashKey, hashEnabled)
		bits |= bit
		return err
	})
	return bits, constraints, err
}

// parseDomConstraint parses an L, L-n, LW or nW expression. special is false
// if expr is not one.
func parseDomConstraint(expr string, allowL, allowW bool) (constraint DomConstraint, special bool, err error) {
	exprUpper := strings.ToUpper(expr)
	option := domOption(exprUpper)
	switch {
	case option == optDomL && !allowL, option == optDomW && !allowW:
		err = domOptionError(expr, exprUpper, option, !allowL && !allowW)
	case exprUpper == "LW", allowL && strings.HasPrefix(exprUpper, "L"):
		constraint, err = parseDomLConstraint(expr, exprUpper)
	case allowW && strings.HasSuffix(exprUpper, "W"):
		constraint, err = parseDomWConstraint(expr, exprUpper)
	default:
		return DomConstraint{}, false, nil
	}
	return constraint, true, err
}

// domOption returns the parse option that accepts exprUpper: DomL for L and
// L-n, DomW for LW and nW, and "" for anything else.
func domOption(exprUpper string) string {
	if exprUpper == "L" {
		return optDomL
	}
	if exprUpper == "LW" {
		return optDomW
	}
	if n, ok := strings.CutPrefix(exprUpper, "L-"); ok && isInt(n) {
		return optDomL
	}
	if n, ok := strings.CutSuffix(exprUpper, "W"); ok && isInt(n) {
		return optDomW
	}
	return ""
}

// isInt reports whether mustParseInt reads text.
func isInt(text string) bool {
	_, err := mustParseInt(text)
	return err == nil
}

// domOptionError returns the error for an L, L-n, LW or nW expression that
// needs option. neither means that both DomL and DomW are off.
func domOptionError(expr, exprUpper, option string, neither bool) error {
	syntax := "extended syntax W"
	switch {
	case neither:
		return optionError(expr, option, errors.New("extended day-of-month syntax requires DomL option (for L, L-n) or DomW option (for nW, LW) to be enabled"))
	case strings.HasPrefix(exprUpper, "L-"):
		syntax = "syntax L-n"
	case strings.HasPrefix(exprUpper, "L"):
		syntax = "syntax " + exprUpper
	}
	return optionError(expr, option, fmt.Errorf("%s requires %s option: %q", syntax, option, expr))
}

// parseDomLConstraint parses L, L-n, or LW expressions.
func parseDomLConstraint(expr, exprUpper string) (DomConstraint, error) {
	switch {
	case exprUpper == "L":
		return DomConstraint{Type: DomLast}, nil
	case exprUpper == "LW":
		return DomConstraint{Type: DomLastWeekday}, nil
	case strings.HasPrefix(exprUpper, "L-"):
		offsetStr := expr[2:] // Skip "L-"
		offset, err := mustParseInt(offsetStr)
		if err != nil {
			return DomConstraint{}, offsetError(withCause(err, "invalid offset", expr))
		}
		if offset < 1 || offset > 30 {
			return DomConstraint{}, offsetError(newParseError(ErrOutOfRange, offsetStr, fmt.Errorf("offset must be 1-30, got %d in %q", offset, expr)))
		}
		return DomConstraint{Type: DomLastOffset, N: int(offset)}, nil
	default:
		return DomConstraint{}, newParseError(ErrExpressionMalformed, expr, fmt.Errorf("invalid L expression: %q", expr))
	}
}

// offsetError returns err as the error for n in L-n.
func offsetError(err error) error {
	return joinErrors(appendErrors(nil, withLimits(err, partOffset, 1, 30), len("L-")))
}

// parseDomWConstraint parses nW expression (nearest weekday to nth day).
func parseDomWConstraint(expr, exprUpper string) (DomConstraint, error) {
	// Remove trailing W
	dayStr := exprUpper[:len(exprUpper)-1]
	day, err := mustParseInt(dayStr)
	if err != nil {
		return DomConstraint{}, withLimits(withCause(withGot(err, expr[:len(expr)-1]), "invalid day", expr), "", 1, 31)
	}
	if day < 1 || day > 31 {
		return DomConstraint{}, withLimits(newParseError(ErrOutOfRange, dayStr, fmt.Errorf("day must be 1-31, got %d in %q", day, expr)), "", 1, 31)
	}
	return DomConstraint{Type: DomNearestWeekday, N: int(day)}, nil
}

// getField returns an Int with the bits set representing all of the times that
// the field represents or error parsing field value.  A "field" is a comma-separated
// list of "ranges".
func getField(field string, r bounds) (uint64, error) {
	var bits uint64
	err := eachItem(field, r.name, true, func(item string) error {
		bit, err := getRange(item, r)
		bits |= bit
		return err
	})
	return bits, err
}

// parseRangeBounds parses the start/end bounds from a cron range expression.
// Returns start, end values, extra bits (starBit if wildcard), and any error.
// A wildcard stands for the whole field, so it cannot start a range: "*-5" is
// an error, not "*".
//
// A range with an error counts as the whole field, so that the step can still
// be checked against the largest range it could have had.
func parseRangeBounds(expr string, lowAndHigh []string, r bounds) (start, end uint, extra uint64, err error) {
	low := lowAndHigh[0]
	wildcard := low == "*" || low == "?"
	if len(lowAndHigh) == 1 {
		if wildcard {
			return r.min, r.max, starBit, nil
		}
		start, err = parseBound(low, "", expr, r)
		if err != nil {
			return r.min, r.max, 0, err
		}
		return start, start, 0, nil
	}

	if wildcard {
		err = newParseError(ErrWildcardRangeStart, low, fmt.Errorf("%s field: %q cannot start a range: %q", r.name, low, expr))
	} else {
		start, err = parseBound(low, partStart, expr, r)
	}
	errs := appendErrors(nil, err, 0)
	if len(lowAndHigh) > 2 {
		text := strings.Join(lowAndHigh, "-")
		return r.min, r.max, 0, joinErrors(slices.Insert(errs, 0, tooManyHyphens(text, text)))
	}
	end, err = parseBound(lowAndHigh[1], partEnd, expr, r)
	errs = appendErrors(errs, err, len(low)+1)
	if len(errs) == 0 && start > end && !r.wraparound {
		errs = append(errs, reversedRange(start, end, expr))
	}
	if len(errs) > 0 {
		return r.min, r.max, 0, joinErrors(errs)
	}
	return start, end, 0, nil
}

// parseBound parses text, one end of the range in expr, and checks it against
// both of the field's limits. Ranges, single values and H(min-max) share it.
// A wraparound range needs every check: 61-1 would otherwise pass and
// underflow the range size.
func parseBound(text, part, expr string, r bounds) (uint, error) {
	which := "beginning"
	if part == partEnd {
		which = "end"
	}
	v, err := parseIntOrName(text, r.names)
	switch {
	case err != nil:
	case v < r.min:
		err = newParseError(ErrOutOfRange, text, fmt.Errorf("%s of range (%d) below minimum (%d): %q", which, v, r.min, expr))
	case v > r.max:
		err = newParseError(ErrOutOfRange, text, fmt.Errorf("%s of range (%d) above maximum (%d): %q", which, v, r.max, expr))
	default:
		return v, nil
	}
	if e, ok := errors.AsType[*ParseError](err); ok {
		e.names = r.names != nil
	}
	return 0, withLimits(err, part, r.min, r.max)
}

// getRange returns the bits indicated by the given expression:
//
//	number | number "-" number [ "/" number ]
//
// or error parsing range.
func getRange(expr string, r bounds) (uint64, error) {
	rangeAndStep := strings.Split(expr, "/")
	lowAndHigh := strings.Split(rangeAndStep[0], "-")

	start, end, extra, err := parseRangeBounds(expr, lowAndHigh, r)
	errs := appendErrors(nil, err, 0)

	var step uint = 1
	var dropped uint64
	switch len(rangeAndStep) {
	case 1:
	case 2:
		// Special handling: "N/step" means "N-max/step".
		if len(lowAndHigh) == 1 {
			end = r.max
			// With stepEnd, drop the values past it. The step is still
			// validated against max, and "*" (extra is starBit) and a start
			// past stepEnd keep them.
			if r.stepEnd != 0 && extra == 0 && start <= r.stepEnd {
				dropped = getBits(r.stepEnd+1, r.max, 1)
			}
		}
		rangeSize := anyStep
		if !r.lenientSteps {
			rangeSize = cyclicRangeSize(start, end, r)
		}
		step, err = parseStep(rangeAndStep[1], expr, rangeSize, "step of range must be a positive number")
		errs = appendErrors(errs, err, len(rangeAndStep[0])+1)
		if step > 1 {
			extra = 0
		}
	default:
		errs = slices.Insert(errs, 0, tooManySlashes(expr))
	}
	if len(errs) > 0 {
		return 0, joinErrors(errs)
	}

	// Handle wraparound ranges (e.g., 22-2 for hours)
	if start > end && r.wraparound {
		return getWraparoundBits(start, end, step, r) | extra, nil
	}

	return getBits(start, end, step)&^dropped | extra, nil
}

// getRangeWithHash handles H (hash) expressions in addition to standard range expressions.
// H expressions use a deterministic hash of the hashKey to select a value within the range.
//
// Supported formats:
//   - H: hash within field bounds
//   - H/N: every N steps starting from hash offset (H/1: every value)
//   - H(min-max): hash within explicit range
//   - H(min-max)/N: every N steps within explicit range starting from hash offset
//
// In the day-of-week field H chooses each of the seven days equally often:
// steps walk the days 0-6 (dowCycle), and a single value that hashed to a
// second Sunday is re-drawn (dowHashSunday7). A step at or above the range
// size selects one value of the range.
func getRangeWithHash(expr string, r bounds, hashKey string, hashEnabled bool) (uint64, error) {
	if !hashEnabled || !strings.HasPrefix(expr, "H") {
		return getRange(expr, r)
	}
	return hashExprBits(expr, r, computeHash(hashKey))
}

// hashExprRange returns the range of hashPart, H or H(min-max), in expr.
func hashExprRange(hashPart, expr string, r bounds) (start, end uint, err error) {
	if hashPart == "H" {
		return r.min, r.max, nil
	}
	if !isHashItem(hashPart) {
		return 0, 0, newParseError(ErrExpressionMalformed, expr, fmt.Errorf("invalid H expression syntax: %q", expr))
	}
	rangeParts := strings.Split(hashPart[2:len(hashPart)-1], "-")
	if len(rangeParts) != 2 {
		return 0, 0, newParseError(ErrExpressionMalformed, expr, fmt.Errorf("invalid H range syntax: %q", expr))
	}
	start, err = parseHashBound(rangeParts[0], partStart, expr, r)
	errs := appendErrors(nil, err, len("H("))
	end, err = parseHashBound(rangeParts[1], partEnd, expr, r)
	errs = appendErrors(errs, err, len("H(")+len(rangeParts[0])+1)
	return start, end, joinErrors(errs)
}

// parseHashBound parses text, one end of the range in the H expression expr.
func parseHashBound(text, part, expr string, r bounds) (uint, error) {
	r.names = nil // H takes numbers only
	v, err := parseBound(text, part, expr, r)
	if _, ok := errors.AsType[*strconv.NumError](err); ok {
		err = withCause(err, "invalid range "+part, expr)
	}
	return v, err
}

// hashExprBits returns the bits an H expression selects under hashValue.
func hashExprBits(expr string, r bounds, hashValue uint64) (uint64, error) {
	// Parse H expression: H, H/N, H(min-max), H(min-max)/N
	rangeAndStep := strings.Split(expr, "/")
	start, end, err := hashExprRange(rangeAndStep[0], expr, r)
	if errors.Is(err, ErrExpressionMalformed) {
		return 0, err // a slash may belong to the part that can't be read
	}
	errs := appendErrors(nil, err, 0)

	// Parse step if present
	var step uint
	switch len(rangeAndStep) {
	case 1:
	case 2:
		step, err = parseStep(rangeAndStep[1], expr, anyStep, "step must be positive")
		if err != nil && !errors.Is(err, ErrStepNotPositive) {
			err = withCause(err, "invalid step", expr)
		}
		errs = appendErrors(errs, err, len(rangeAndStep[0])+1)
	default:
		errs = slices.Insert(errs, 0, tooManySlashes(expr))
	}
	if len(errs) > 0 {
		return 0, joinErrors(errs)
	}

	// Any written step selects values, H/1 included: like */1 it means every
	// value of the range.
	if len(rangeAndStep) == 2 {
		return getHashStepBits(start, end, step, r, hashValue), nil
	}

	// Simple H: hash selects a single value within the range
	return getHashSingleBit(start, end, r, hashValue), nil
}

// isDowBounds reports whether r are the day-of-week bounds, the only field
// whose range is 0-7.
func isDowBounds(r bounds) bool {
	return r.min == dow.min && r.max == dow.max
}

// dowCycle maps a day-of-week range onto the seven distinct days. The field
// accepts 0-7 with 0 and 7 both meaning Sunday, so walking 0-7 visits Sunday
// twice: a step through a range such as 5-1 would count it as two days. On
// the cycle 0-6 a 7 is read as Sunday (0), and 0-7 as the whole week. Ranges
// of other fields are returned unchanged.
func dowCycle(start, end uint, r bounds) (newStart, newEnd uint, newBounds bounds) {
	if !isDowBounds(r) {
		return start, end, r
	}
	if start == 0 && end == 7 {
		end = 6
	}
	r.max = 6
	return start % 7, end % 7, r
}

// cyclicRangeSize returns the number of values from start to end, wrapping
// past r.max when start > end.
func cyclicRangeSize(start, end uint, r bounds) uint {
	if start > end {
		// Wraparound: [start..max] + [min..end]
		return (r.max - start + 1) + (end - r.min + 1)
	}
	return end - start + 1
}

// getHashStepBits generates bits for H/step expression with optional wraparound.
// In the day-of-week field it steps through the seven distinct days (dowCycle).
func getHashStepBits(start, end, step uint, r bounds, hashValue uint64) uint64 {
	start, end, r = dowCycle(start, end, r)
	rangeSize := cyclicRangeSize(start, end, r)
	stepOffset := uint(hashValue % uint64(step))
	if stepOffset >= rangeSize {
		// A step above the range size leaves offsets past the end of the
		// range. Those keys get a value from the rest of the hash, which keeps
		// the choice uniform and every other key's value unchanged.
		stepOffset = uint(hashValue / uint64(step) % uint64(rangeSize))
	}
	firstValue := start + stepOffset

	// Handle wraparound case
	if start > end {
		var bits uint64
		fieldSize := r.max - r.min + 1
		extendedEnd := end + fieldSize
		for v := firstValue; v <= extendedEnd; v += step {
			val := v
			if val > r.max {
				val = (val-r.min)%fieldSize + r.min
			}
			bits |= 1 << val
		}
		return bits
	}

	// Normal case: generate values from firstValue to end with step
	var bits uint64
	for v := firstValue; v <= end; v += step {
		bits |= 1 << v
	}
	return bits
}

// getHashSingleBit generates a single bit for simple H expression with optional wraparound.
func getHashSingleBit(start, end uint, r bounds, hashValue uint64) uint64 {
	rangeSize := cyclicRangeSize(start, end, r)
	fieldSize := r.max - r.min + 1
	val := start + uint(hashValue%uint64(rangeSize))
	if val > r.max {
		// Wraparound past the field maximum
		val = (val-r.min)%fieldSize + r.min
	}
	if val == 7 && isDowBounds(r) {
		val = dowHashSunday7(start, end, rangeSize, hashValue)
	}
	return 1 << val
}

// dowHashSunday7 resolves a day-of-week H that hashed to 7. When the range
// also holds 0 (0-7, or any range wrapping past Saturday), 7 is a second
// Sunday, and keeping it would choose Sunday twice as often. Keys that land on
// it are spread over the range's distinct days with the rest of the hash, so
// every day gets the same share and all other keys keep their day. When 7 is
// the range's only Sunday it is returned as 0.
func dowHashSunday7(start, end, rangeSize uint, hashValue uint64) uint {
	if start <= end && start != 0 {
		return 0
	}
	// Position of 7 in the walk start, start+1, ... (mod 8); skip it.
	pos7 := (7 - start) % 8
	j := uint(hashValue / uint64(rangeSize) % uint64(rangeSize-1))
	if j >= pos7 {
		j++
	}
	return (start + j) % 8
}

// parseIntOrName returns the (possibly-named) integer contained in expr.
func parseIntOrName(expr string, names map[string]uint) (uint, error) {
	if names != nil {
		if namedInt, ok := names[strings.ToLower(expr)]; ok {
			return namedInt, nil
		}
	}
	num, err := mustParseInt(expr)
	if err != nil && names != nil {
		if e, ok := errors.AsType[*ParseError](err); ok {
			e.names = true
		}
	}
	return num, err
}

// mustParseInt parses the given expression as an int or returns an error.

// validateTimezone checks if the timezone string is safe to pass to time.LoadLocation.
// It enforces length limits and character restrictions to prevent DoS attacks via
// crafted timezone strings.

// isValidTimezoneChar returns true if r is a valid character in a timezone name.
// Valid chars: letters, digits, slash, underscore, hyphen, plus, colon.
func isValidTimezoneChar(r rune) bool {
	// Valid chars: A-Z, a-z, 0-9, /, _, -, +, :
	if r >= 'A' && r <= 'Z' {
		return true
	}
	if r >= 'a' && r <= 'z' {
		return true
	}
	if r >= '0' && r <= '9' {
		return true
	}
	return r == '/' || r == '_' || r == '-' || r == '+' || r == ':'
}

func validateTimezone(tz string) error {
	const maxTimezoneLen = 64 // IANA timezone names are well under this limit
	if len(tz) == 0 {
		return errors.New("empty timezone string")
	}
	if len(tz) > maxTimezoneLen {
		return fmt.Errorf("timezone string too long (max %d chars)", maxTimezoneLen)
	}
	for i, r := range tz {
		if !isValidTimezoneChar(r) {
			return fmt.Errorf("invalid character %q at position %d in timezone", r, i)
		}
	}
	return nil
}

func mustParseInt(expr string) (uint, error) {
	num, err := strconv.Atoi(expr)
	if err != nil {
		kind := ErrUnknownValue
		switch {
		case expr == "":
			kind = ErrMissingPart
		case strings.Trim(expr[1:], "0123456789") != "": // Atoi reads no further than the digit that is too many
		case errors.Is(err, strconv.ErrRange) && expr[0] == '-':
			kind = ErrNegativeValue
		case errors.Is(err, strconv.ErrRange):
			kind = ErrOutOfRange
		}
		return 0, newParseError(kind, expr, fmt.Errorf("failed to parse int from %q: %w", expr, err))
	}
	if num < 0 {
		return 0, newParseError(ErrNegativeValue, expr, fmt.Errorf("negative number (%d) not allowed: %q", num, expr))
	}

	return uint(num), nil
}

// getBits sets all bits in the range [low, high], modulo the given step size.
func getBits(low, high, step uint) uint64 {
	var bits uint64

	// If step is 1, use shifts.
	if step == 1 {
		return ^(math.MaxUint64 << (high + 1)) & (math.MaxUint64 << low)
	}

	// Else, use a simple loop.
	for i := low; i <= high; i += step {
		bits |= 1 << i
	}
	return bits
}

// getWraparoundBits generates bits for a wraparound range where start > end.
// For example, 22-2 with bounds 0-23 generates bits for [22,23,0,1,2], and
// 5-1/2 in the day-of-week field Fri and Sun.
//
// Algorithm (based on Quartz scheduler):
//  1. Extend end by rangeSize to create virtual contiguous range
//  2. Iterate from start to extendedEnd with step
//  3. Normalize values back to valid range using modulo
func getWraparoundBits(start, end, step uint, r bounds) uint64 {
	// A day-of-week step walks the seven distinct days, so Sunday (0 and 7)
	// counts once; 7-2/2 becomes 0-2/2. Without a step the bits are the same
	// either way once NormalizeDOW folds 7 into 0.
	if step > 1 {
		start, end, r = dowCycle(start, end, r)
		if start <= end {
			return getBits(start, end, step)
		}
	}

	var bits uint64
	rangeSize := r.max - r.min + 1

	// Extend end to create virtual contiguous range
	extendedEnd := end + rangeSize

	for i := start; i <= extendedEnd; i += step {
		val := i
		if val > r.max {
			// Normalize: (val - min) % rangeSize + min
			val = (val-r.min)%rangeSize + r.min
		}
		bits |= 1 << val
	}
	return bits
}

// all returns all bits within the given bounds (plus the star bit).
func all(r bounds) uint64 {
	return getBits(r.min, r.max, 1) | starBit
}

// descriptorSpec creates a SpecSchedule for descriptor-based schedules, applying
// the parser's search limit and DST option.
// Second and Minute are always set to first value (0). Hour, Dom, Month, Dow vary.
func (p Parser) descriptorSpec(hour, dom, month, dow uint64, loc *time.Location) *SpecSchedule {
	return &SpecSchedule{
		Second:         1 << seconds.min,
		Minute:         1 << minutes.min,
		Hour:           hour,
		Dom:            dom,
		Month:          month,
		Dow:            dow,
		Year:           nil, // nil = any year (wildcard)
		Location:       loc,
		MaxSearchYears: p.maxSearchYears,
		DSTSkip:        p.options&DSTSkip != 0,
	}
}

// Cron descriptor keywords accepted by parseDescriptor. The calendar and
// trigger keywords are matched exactly; the three interval keywords are
// matched as prefixes of "<keyword> <duration>" expressions.
const (
	descriptorYearly   = "@yearly"
	descriptorAnnually = "@annually"
	descriptorMonthly  = "@monthly"
	descriptorWeekly   = "@weekly"
	descriptorDaily    = "@daily"
	descriptorMidnight = "@midnight"
	descriptorHourly   = "@hourly"
	descriptorEvery    = "@every "
	// descriptorEveryAligned fires on the epoch grid (AlignedSchedule) and
	// descriptorEveryStart counts from the start (ConstantDelaySchedule),
	// whatever the parser's AlignEvery option says about plain @every.
	descriptorEveryAligned = "@every_aligned "
	descriptorEveryStart   = "@every_start "
	descriptorTriggered    = "@triggered"
	descriptorManual       = "@manual"
	descriptorNone         = "@none"
)

// parseDescriptor returns a predefined schedule for the expression, or error
// if none matches or the parser does not accept descriptors.
func (p Parser) parseDescriptor(descriptor string, loc *time.Location) (Schedule, error) {
	if p.options&Descriptor == 0 {
		return nil, optionError(descriptor, optDescriptor, fmt.Errorf("parser does not accept descriptors: %q", descriptor))
	}
	// Normalize DOW bits so that both Sunday=0 and Sunday=7 are handled consistently
	allDow := NormalizeDOW(all(dow))
	switch descriptor {
	case descriptorYearly, descriptorAnnually:
		return p.descriptorSpec(1<<hours.min, 1<<dom.min, 1<<months.min, allDow, loc), nil
	case descriptorMonthly:
		return p.descriptorSpec(1<<hours.min, 1<<dom.min, all(months), allDow, loc), nil
	case descriptorWeekly:
		return p.descriptorSpec(1<<hours.min, all(dom), all(months), 1<<dow.min, loc), nil
	case descriptorDaily, descriptorMidnight:
		return p.descriptorSpec(1<<hours.min, all(dom), all(months), allDow, loc), nil
	case descriptorHourly:
		return p.descriptorSpec(all(hours), all(dom), all(months), allDow, loc), nil
	case descriptorTriggered, descriptorManual, descriptorNone:
		return TriggeredSchedule{}, nil
	}
	return p.intervalSchedule(descriptor)
}

// intervalSchedule returns the schedule for an interval descriptor such as
// "@every 1h", or error if none matches.
func (p Parser) intervalSchedule(descriptor string) (Schedule, error) {
	for _, kw := range []string{descriptorEveryAligned, descriptorEveryStart, descriptorEvery} {
		if !strings.HasPrefix(descriptor, kw) {
			continue
		}
		text := descriptor[len(kw):]
		duration, err := time.ParseDuration(text)
		if err != nil {
			e := newParseError(ErrDurationInvalid, text, fmt.Errorf("failed to parse duration %q: %w", descriptor, err))
			e.Offset = len(kw)
			return nil, e
		}
		if p.minEveryInterval > 0 && duration < p.minEveryInterval && p.options&EveryRoundUp == 0 {
			e := newParseError(ErrIntervalTooShort, text,
				fmt.Errorf("%s duration must be at least %v: %q", strings.TrimSpace(kw), p.minEveryInterval, descriptor))
			e.Offset, e.MinInterval = len(kw), p.minEveryInterval
			return nil, e
		}
		if kw == descriptorEveryAligned || kw == descriptorEvery && p.options&AlignEvery != 0 {
			return EveryAlignedWithMin(duration, p.minEveryInterval), nil
		}
		return EveryWithMin(duration, p.minEveryInterval), nil
	}

	return nil, newParseError(ErrDescriptorUnknown, descriptor, fmt.Errorf("unrecognized descriptor: %q", descriptor))
}
