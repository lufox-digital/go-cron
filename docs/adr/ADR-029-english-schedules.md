# ADR-029: English Schedules

## Status
Accepted

## Date
2026-12-11

## Context

Issue #299 asks for schedules in English, such as "weekdays at 6pm", beside cron
specs. `DescribeSpec` (#205) already writes English for a spec. This is the
other direction, and [ADR-020](ADR-020-feature-scope-boundary.md) lists it as a
feature of similar libraries with a low priority.

`ScheduleParser` has one method, `Parse(spec)`, so a parser for English can be
passed to `WithParser`. Two things did not fit:

- `Cron` passes a job's name, the key of an `H` expression, only to the built-in
  `Parser` ([ADR-028](ADR-028-entry-name-as-hash-key.md)). Under a parser that
  wraps it, `H` in a cron spec would lose the name.
- A `ParseError` had a text only for the kinds of package `cron`.

## Decision

1. **A sub-package, `human`.** It wraps a `cron.Parser`, which reads every text
   that is not in English. `cron` does not import it, so a program that has no
   English does not pay for it.
2. **A text in English starts with `@lang-en`.** The parser does not guess the
   language from the words, so a mistyped cron spec gets the cron parser's error,
   and English gets the English one. `@lang-` is followed by an ISO 639 code of
   2 or 3 letters, which leaves room for other languages; another code is an
   error of its own kind, `ErrLanguageUnsupported`, that names the code. The mark
   is in lower case, as the descriptors of `cron` are. A time zone comes after
   the mark.
3. **English becomes a cron spec**, which the wrapped parser reads. Validation,
   time zones, DST and parse options are then those of the spec.
4. **One exception:** "every 2 days at 9 am" has no cron spec, so it has a
   schedule of its own, which adds days to the last run. It is in `human`, and
   keeps no state. [ADR-026](ADR-026-aligned-intervals.md) stands: an `@every`
   duration has no days or weeks.
5. **When in doubt, an error.** "every 7 minutes" does not come out even in an
   hour, so it is an error that offers the wordings with one meaning.
6. **`NamedParser`**, an optional interface for a `ScheduleParser` that takes a
   job's name. Its method is `ParseNamed`, a name that `Parser` does not have, so
   that embedding `Parser` does not provide it by accident. ADR-028's
   amendment has the rules.
7. **A `ParseError` of a kind from another package prints its `Err`.**
8. **A zone's name is written as the tz database spells it**, taken from the
   system's zone files, so a spec written on a system whose file system ignores
   case (macOS) loads on one that minds it (Linux). "GMT" is read as a zone, as
   "UTC" is, since it is UTC+0 all year; abbreviations that change with summer
   time, such as "EST", stay an error. After `TZ=` and `CRON_TZ=`, any name in
   the tz database is read, "EST" too, as in a cron spec.
9. **A text that says a join the parser doesn't have is an error.** "on the
   13th of the month when it falls on Friday" and "on the 13th of the month or
   on any Friday" are the same cron spec, `0 0 13 * 5`, which runs on other days
   with `DowOrDom` than without. `New` finds out how its parser joins the day
   fields, and where it takes a year, by parsing specs, as it does for seconds.
   The reader gives a spec only when the text says the join the parser has:
   "or on any" without `DowOrDom` is `cron.ErrOptionRequired`, and "when it
   falls on" with it is `ErrNoCronForm`, unless `StepWildcard` makes a star step
   mean both days. A year needs `Year` or `YearOptional`, and one below 100 is
   `cron.ErrOutOfRange`, as the parser takes it for another field.
10. **A description of days, months and years reads back.** Notes, such as
    "(every 2 days, starting over each month)", and the clauses on short months
    are read and checked against the days, and don't change them; one that
    contradicts the days is `ErrNoteMismatch`.

Pinned by: decision 1 by the compiler (`cron` doesn't import `human`); 2 by
`TestLanguageMark` and `TestLanguageMessages`; 3 by `TestCronSpecs`, `TestSpec`
and `TestIssuePhrases`; 4 by `TestEveryDaysSpec`, `TestEveryDaysNext`,
`TestEveryDaysPrev` and `TestEveryDaysInCron`; 5 by `TestEveryUneven` and
`TestErrors` in `human`; 6 by `TestNamedParser`, `TestNamedParserEmbedsParser`,
`TestNamedParserValidateSpec`, `TestNamedParserUpdates` and `TestParseNamed`;
7 by `TestParseErrorTextFallback`; 8 by `TestZoneSpelling`, `TestZones` and
`TestZoneErrors`; 9 by `TestJoinedDays`, `TestJoinedDaysLayouts`,
`TestJoinedDaysBesideClauses`, `TestYearLayouts` and `TestYearErrors`; 10 by
`TestDescribeRoundTrip`, `TestDescribeRoundTripDays`, `TestDateNotes`,
`TestShortMonths` and `TestShortMonthErrors`.

## Consequences

### Positive
- What a text means can be shown as a cron spec (`Parser.Spec`).
- A change to the cron parser or to `Next` covers English too.
- Any custom parser can now use job names for `H`.

### Negative
- English without the mark gets the cron parser's error, which does not mention
  the mark: "weekdays at 6pm" is a spec with too few fields.
- Only what a cron spec can say works, with the one exception. "9 am and 5:30 pm"
  needs two jobs.
- "every 3 weeks" starts again with the program, as `@every` does.
- The first package besides `cron`: `go test -fuzz` needs to name one of them.

## Alternatives Considered

### 1. Build the schedule directly
Rejected: it would repeat the parser's rules. The mark that tells a `*` from a
full range, for example, is private to `cron`.

### 2. A table of phrases
Rejected: it can't cover what `DescribeSpec` writes.

### 3. A function in package `cron`, `cron.HumanParser()`
Rejected: the issue asks for a sub-package, and `cron` cannot import a package
that imports `cron`.

### 4. `github.com/lnquy/cron`
Rejected: it goes from cron to English only, and go-cron has no dependencies.

### 5. Tell English from cron by its words
Rejected: it is a guess. A text that cron could almost read, such as "mon fri" or
"0 9 1 1 Monday", got an error from one parser when the writer meant the other.

### 6. A parser for English only
Rejected: a `Cron` takes one parser, so a program with both kinds of text would
need a mark of its own.

## References

- Issue #299, `docs/HUMAN.md`
- [ADR-020](ADR-020-feature-scope-boundary.md), [ADR-026](ADR-026-aligned-intervals.md), [ADR-028](ADR-028-entry-name-as-hash-key.md)
