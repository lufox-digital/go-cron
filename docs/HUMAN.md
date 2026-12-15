# Schedules in English

The package `github.com/netresearch/go-cron/human` reads schedules in English
beside cron specs. A text in English starts with `@lang-en`:

```go
import (
    cron "github.com/netresearch/go-cron"
    "github.com/netresearch/go-cron/human"
)

c := cron.New(cron.WithParser(human.New(cron.FullParser())))

c.AddFunc("@lang-en weekdays at 6pm", task)
c.AddFunc("@lang-en every 5 minutes", task)
c.AddFunc("0 9 * * MON-FRI", task) // cron specs still work
```

An English text is translated to a cron spec, and runs exactly as that spec
does. The exception is every N days or weeks at a time of day, such as "every 2
days at 9 am": it runs, but has no cron spec, so `Spec` returns an error (see
[Every N days or weeks](#every-n-days-or-weeks)). `Spec` shows the translation:

```go
spec, err := human.New(cron.FullParser()).Spec("@lang-en weekdays at 6pm") // "0 18 * * 1-5"
```

## The mark `@lang-en`

A text that starts with `@lang-en` and a space is read as English; white space in
front of the mark is skipped, and a time zone in front of it is an error. Any other text goes to the cron parser as it is: a
mistyped cron spec gets the cron parser's error, and so does English without the
mark. The mark leaves room for other languages: `@lang-` and a code of 2 or 3
letters, as in ISO 639. Another code, such as `@lang-fr`, is the error `language
"fr" is not supported`. The mark is in lower case, as go-cron's descriptors such
as `@daily` are: `@LANG-EN` is an error that suggests `@lang-en`.

A time zone comes after the mark, and means what it means in a cron spec. A zone
in front of the mark is an error:

```text
@lang-en CRON_TZ=America/New_York daily at 9 am
```

The tables below leave the mark out.

## The parser inside

`human.New` takes the parser for the cron specs, both the ones you write and the
ones that English stands for. Its parse options apply to both. `cron.FullParser()`
accepts everything on this page; `cron.StandardParser()` has no seconds, and none
of "last day", "last weekday", "nearest" and "third Friday".

`WithSeconds`, `WithSecondOptional`, `WithMinEveryInterval` and
`WithMaxSearchYears` replace the parser of a `Cron`, so behind `WithParser` they
remove the English. Configure the parser inside instead:

```go
p := cron.FullParser().WithMinEveryInterval(time.Minute)
c := cron.New(cron.WithParser(human.New(p)))
```

The minimum applies to texts that stand for `@every`, as it does in cron specs:
"every 7 seconds from Unix epoch" is rejected here, "every 5 seconds" is not.

## What you can write

Upper and lower case don't matter, except in the mark `@lang-en`, the prefixes
`TZ=` and `CRON_TZ=`, and a duration such as "1h30m". The parts of a text can be in any order, each of them
once.

### Times

| Text | Cron spec |
|---|---|
| `at 9am`, `at 9:00 am`, `at 9:00` | `0 9 * * *` |
| `at 17:30`, `at 5:30 pm` | `30 17 * * *` |
| `at noon`, `at 12 pm` | `0 12 * * *` |
| `at midnight`, `at 12 am` | `0 0 * * *` |
| `at 9:30:15 am` | `15 30 9 * * *` |
| `at 9 am, 1 pm, and 5 pm` | `0 9,13,17 * * *` |

Without a time, a day starts at midnight. "at 9" alone is an error, as it could
be 9 am or 9 pm. So is "at 5:00 and 6:00 pm". Times such as "9 am and 5:30 pm" need two jobs, because a cron
spec runs at each of its minutes in each of its hours.

### Days and months

| Text | Cron spec |
|---|---|
| `daily`, `every day` | `0 0 * * *` |
| `weekdays`, `every weekday` | `0 0 * * 1-5` |
| `weekends` | `0 0 * * 0,6` |
| `every Monday`, `Mondays`, `on Monday` | `0 0 * * 1` |
| `on Monday, Wednesday, and Friday` | `0 0 * * 1,3,5` |
| `Monday thru Friday`, `mon to fri` | `0 0 * * 1-5` |
| `on the 1st and 15th`, `on the 1st and 15th of the month` | `0 0 1,15 * *` |
| `first day of the month` | `0 0 1 * *` |
| `last day of the month` | `0 0 L * *` |
| `last weekday of the month` | `0 0 LW * *` |
| `on the weekday nearest the 15th` | `0 0 15W * *` |
| `on the third Friday`, `on the last Friday` | `0 0 * * 5#3`, `0 0 * * 5#L` |
| `in June`, `in January thru March` | `0 0 * 6 *`, `0 0 * 1-3 *` |

### Every N

| Text | Cron spec |
|---|---|
| `every minute`, `every hour`, `hourly` | `* * * * *`, `0 * * * *`, `0 * * * *` |
| `every 5 minutes`, `every 5m` | `*/5 * * * *` |
| `every 2 hours`, `every other hour` | `0 */2 * * *` |
| `every 5 minutes on weekdays` | `*/5 * * * 1-5` |
| `at 15 minutes past the hour` | `15 * * * *` |
| `at the top of every hour` | `0 * * * *` |
| `weekly`, `weekly on Friday` | `0 0 * * 0`, `0 0 * * 5` |
| `monthly`, `monthly on the 15th` | `0 0 1 * *`, `0 0 15 * *` |
| `every 2 months` | `0 0 1 */2 *` |
| `yearly` | `0 0 1 1 *` |

"yearly" with a day needs a month too, as in "yearly on the 15th in June".

Seconds, minutes, hours and months have to come out even: 5 minutes fill an hour
12 times. 7 minutes don't, so "every 7 minutes" is an error. Say from where it
counts:

| Text | Cron spec | Runs |
|---|---|---|
| `every 7 minutes, starting over each hour` | `*/7 * * * *` | At minutes 0, 7, … 56, and 0 again |
| `every 7 minutes from Unix epoch` | `@every_aligned 7m` | Every 7 minutes, the same times after a restart |
| `every 7 minutes from when scheduling started` | `@every_start 7m` | Every 7 minutes, other times after a restart |

### Every N days or weeks

Days and weeks never come out even in a month. They count from the last run, or
from the start of the scheduler:

| Text | Cron spec | Runs after a start on December 27, 2026 at 10:05:20 |
|---|---|---|
| `every 2 days` | `@every_start 48h` | December 29 at 10:05:20, December 31 at 10:05:20 |
| `every 2 days at 9 am` | none | December 29 at 9:00, December 31 at 9:00, January 2 at 9:00 |
| `every 2 days, starting over each month` | `0 0 */2 * *` | December 29, December 31, January 1, January 3 |

> [!IMPORTANT]
> A restart starts the count again. "every 3 weeks" never runs in a program that
> restarts every week. Use a cron spec or "starting over each month" if the days
> have to stay the same.

- "every 2 days" is an exact 48 hours, so its runs move by an hour when the clocks
  change. "every 2 days at 9 am" stays at 9 am.
- "every 7 days" is seven days after the start. "every week" is Sunday.

### Time zones

| Text | Zone |
|---|---|
| `at 9 am every day New York time` | `America/New_York` |
| `at 9 am every day in America/New_York` | `America/New_York` |
| `at 9 am UTC` | `UTC` |
| `at 9 am GMT` | `GMT` |
| `CRON_TZ=America/New_York daily at 9 am`, after the mark | `America/New_York` |

A city is the last part of a name in the tz database. Abbreviations such as "EST"
are an error: "EST" doesn't change to summer time, and "CST" is more than one
zone. "GMT" is read, as it is UTC+0 all year; for the time in London, write
"London time". After `TZ=` or `CRON_TZ=`, any name in the tz database is read, as
in a cron spec, so `TZ=EST` is too. Without a zone, the times are the scheduler's.

A zone's name, also after `TZ=` or `CRON_TZ=`, is found in any case, and written
in the spec as the tz database spells it ("us/eastern" is `US/Eastern`), by
looking it up in the system's zone files in `/usr/share/zoneinfo`. Where that
directory is missing, as on Windows, in a container that has the zones only in
the program (`time/tzdata`), or with the zones elsewhere through `ZONEINFO`, a
name needs the capitals of the tz database where they are unusual, as in
"McMurdo" or "US/Eastern". So does a zone that the directory lacks, such as the
`US/` names on systems that install them separately.

## Descriptions

`DescribeSpec` writes a spec in English. The package reads the descriptions that
have the forms on this page, with the mark in front, the shift from UTC of a zone
named after a city included: "at 9 am every day New York time, 5 hours behind UTC,
4 hours from March to November". The shift has no effect, as the zone says it. A
zone that has no area in the tz database, such as `Japan`, is not read from a
description ("Japan time"); write "Tokyo time" or `TZ=Japan`.

## Errors

`Parse` returns a `*cron.ParseErrors`, as the cron parser does. It has the first
mistake:

```text
"@lang-en evry 5 minutes": "evry" is not a word for a schedule, did you mean "every"?
```

| Kind | Meaning |
|---|---|
| `human.ErrUnknownWord` | A word that is not about a schedule, a language code that is not 2 or 3 letters, or a mark in upper case |
| `human.ErrMisplacedWord` | Words that don't fit with the rest, such as a second time, or a time zone in front of the mark |
| `human.ErrMissingWord` | The text ends too early, or the language code is missing after `@lang-` |
| `human.ErrTimeInvalid` | A time such as "25:00", or "9", which could be one of two |
| `human.ErrUneven` | An interval that doesn't come out even |
| `human.ErrNoCronForm` | A schedule that no cron spec stands for |
| `human.ErrLanguageUnsupported` | A language mark other than `@lang-en`, such as `@lang-fr` |
| `human.ErrNoStandardFields` | The parser inside lacks a field: English needs minute, hour, day of the month, month and day of the week |

Kinds of package `cron` are used where they fit, such as `cron.ErrOutOfRange` and
`cron.ErrTimeZoneUnknown`.

A text without the mark gets the cron parser's error.

## Grammar

```ebnf
// "x" literal, [x] optional, a | b choice, x+ one or more.

start:  "@lang-en" [prefix] clause+    // each kind of clause at most once
prefix: ("TZ=" | "CRON_TZ=") NAME
clause: [","] (time | days | month | repeat | origin | zone)

time:    "at" list{clock}
clock:   "noon" | "midnight" | H [":" MM [":" SS]] ("am" | "pm") | H ":" MM [":" SS]
days:    "daily" | "every" "day"
       | ["on" | "every"] (list{DAY [thru DAY]} | "weekday" | "weekdays" | "weekend" | "weekends")
       | ["on"] list{monthday} [ofmonth]
       | ["on"] "the" "weekday" "nearest" "the" ORD [ofmonth]
       | ["on"] ["the"] NTH DAY [ofmonth]
monthday: ["the"] (ORD | "first" "day" | "last" "day" | "last" "weekday")
ofmonth: "of" ["the" | "every"] "month"
month:   "in" list{MONTH [thru MONTH]}
repeat:  "every" ([INT | "other"] unit | DURATION)    // a Go duration: 90m, 1h30m
       | "hourly" | "weekly" | "monthly" | "yearly"
       | "at" ("the" "top" "of" | INT ("minute" | "minutes") "past") ("the" | "every") "hour"
origin:  "starting" "over" "each" unit
       | "from" "when" "scheduling" "started"
       | "from" "Unix" "epoch"
zone:    "UTC" | "GMT" | "in" NAME | ["in"] CITY "time"       // and the shift of a description
unit:    "second" | "minute" | "hour" | "day" | "week" | "month" | "year", or with an s
thru:    "thru" | "through" | "to"
list{x}: x, with commas, "and" or both between two of them

ORD:   1st … 31st
NTH:   "first" … "fifth" | "last"
DAY:   "Sunday" … "Saturday", in full, with an s, or cut to three letters
MONTH: "January" … "December", in full or cut to three letters
```
