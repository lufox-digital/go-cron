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
accepts everything on this page except "or on any", which needs `DowOrDom`, as the
table below says; `cron.StandardParser()` has no seconds, and none of "last day",
"last weekday", "nearest" and "third Friday".

These options of the parser inside change what a text can say about days and
years:

| Option | Effect |
|---|---|
| `DowOrDom` | A spec with a day of the month and a day of the week runs on the days that match either one. Without it, on the days that match both. "or on any" needs it |
| `StepWildcard` | With `DowOrDom`, a field that starts with a star step, as `*/2` does, means both days again |
| `Year`, `YearOptional` | The parser takes a year field. A text with a year needs one of them. `cron.FullParser()` has `YearOptional` |

`human.New` tries a few specs to find out how its parser joins the day fields and
where it takes a year. A text whose days the parser would run differently is an
error, never a schedule on other days. The next section has the details.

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
`TZ=` and `CRON_TZ=`, and a duration such as "1h30m". The parts of a text can be
in any order, each of them once. A range of hours is one part with the interval
in front of it: "every hour from 9 am to 5 pm on weekdays", not "every hour on
weekdays from 9 am to 5 pm".

### Times

| Text | Cron spec |
|---|---|
| `at 9am`, `at 9:00 am`, `at 9 a.m.`, `at 9:00` | `0 9 * * *` |
| `9 am daily`, `daily 9 am` | `0 9 * * *` |
| `noon daily`, `daily noon` | `0 12 * * *` |
| `at 17:30`, `at 5:30 pm` | `30 17 * * *` |
| `at noon`, `at 12 pm` | `0 12 * * *` |
| `at midnight`, `at 12 am` | `0 0 * * *` |
| `at 9:30:15 am` | `15 30 9 * * *` |
| `at 9 am, 1 pm, and 5 pm` | `0 9,13,17 * * *` |

Without a time, a day starts at midnight. "noon", "midnight" and a time with "am",
"pm" or minutes need no "at": "weekdays 17:30" is `30 17 * * 1-5`. "at 9" and
"daily 9" are errors, as the 9 could be 9 am or 9 pm. So is "at 5:00 and 6:00 pm".
Times such as "9 am and 5:30 pm" need two jobs, because a cron spec runs at each of
its minutes in each of its hours. A time behind a range of hours keeps its "at":
"every hour from 9 am thru 5 pm and at 11 pm".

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
| `on the third Friday`, `on the 3rd Friday`, `on the last Friday` | `0 0 * * 5#3`, `0 0 * * 5#3`, `0 0 * * 5#L` |
| `on the first and third Friday`, `on the 1st and 3rd Friday` | `0 0 * * 5#1,5#3` |
| `on the 1st thru 5th of the month` | `0 0 1-5 * *` |
| `on the 1st, 3rd, 5th, … 31st of the month` | `0 0 1-31/2 * *` |
| `3 days before the last day of the month` | `0 0 L-3 * *` |
| `on the 1st, the weekday nearest the 15th, and 3 days before the last day of the month` | `0 0 1,15W,L-3 * *` |
| `on Friday thru Monday` | `0 0 * * 5-1` |
| `on Monday and the third Friday` | `0 0 * * 1,5#3` |
| `on the 13th of the month when it falls on Friday` | `0 0 13 * 5`, without `DowOrDom` |
| `on the 13th of the month or on any Friday` | `0 0 13 * 5`, with `DowOrDom` |
| `in June`, `in January thru March` | `0 0 * 6 *`, `0 0 * 1-3 *` |
| `in year 2027`, `in years 2027 thru 2030` | `0 0 * * * 2027`, `0 0 * * * 2027-2030` |
| `in years 2027, 2034, 2041, … 2097` | `0 0 * * * 2027-2097/7` |

The rows with a year are for a parser with `Year` or `YearOptional`, which has a
year field after the day of the week.

A range of days takes "thru", "through" or "to". A range whose end comes before
its start wraps around the end of the month or the week: "on the 25th thru 5th of
the month" is `25-5`, "on Friday thru Monday" is `5-1`. Beside a month or a year,
and after "every 2 months" or "every year", a range of days past the end of the
month is an error: "on the 25th thru 5th in January" could be January 25 thru
February 5 or the two ends of January. Write "on the 1st thru 5th and 25th thru
31st in January" for the two ends. An ellipsis carries on a step, as it does
for minutes: "on the 1st, 3rd, 5th, … 31st" is `1-31/2`, and its last day has to
be on the step. A list can mix a day by number, "the last day", "the last
weekday", "the weekday nearest the 15th" and "3 days before the last day", where
the number is 1 to 30 and any other is `cron.ErrOutOfRange`. The number belongs to
the days, not to a time or a year in front of it: "at noon, 3 days before the last
day of the month" is `0 12 L-3 * *`.

A range of months past the end of the year is read beside a year too, as the
months of that year: "in November thru February in year 2027" is January,
February, November and December 2027, `0 0 * 11-2 * 2027`.

In a list of days of the week, a counted day, "the second Friday" or "the last
Friday", can stand beside a named one: "on Monday and the third Friday". After
"every", it needs "the": "every Monday and the second Friday" is read, "every
Monday and second Friday" is an error, as "every second Friday" could mean every
other week. Several counts can share a day: "on the first, third and last Friday".
One "the" covers every count behind it, also with only a comma: "on the 1st, 3rd
Friday" is the first and the third Friday, `5#1,5#3`.
Behind a count in digits, "the" is an error: in "on the 1st and the 3rd Friday", the
1st could be the day of the month. So is a count twice, "on the 1st and first Friday".

A year is "in year 2027"; more than one are "in years" and a list, with ranges,
"2027 and 2029", and an ellipsis for a step: "in years 2027, 2034, 2041, … 2097".
"in 2027" is an error that suggests "year 2027".
A year below 100 is `cron.ErrOutOfRange`, as with `YearOptional` a small number
in the year place could be another field. A range that ends before it starts is
`cron.ErrReversedRange`, and one with more than 100,000 years is
`cron.ErrTooManyValues`, as in a cron spec. A text with a year, and a parser
without `Year` or `YearOptional`, is `cron.ErrOptionRequired`.

"monthly" takes days of the month and a counted day of the week: "monthly on the
1st and 15th", "monthly on the last day", "monthly on the third Friday". "weekly"
takes days of the week by name, weekdays or weekends: "weekly on Monday and
Friday". Anything else is `human.ErrMisplacedWord`: "monthly on Monday" and a
mixed list, "monthly on Monday and the third Friday", as both would run every
Monday; a choice of days of both fields, "monthly on the 13th when it falls on
Friday" and "monthly on the 1st or on any Monday"; and "weekly on the 1st".

### Both day fields

A cron spec with a day of the month and a day of the week, such as `0 0 13 * 5`,
runs on the days that match both, or with `DowOrDom` on the days that match
either. English says which: "when it falls on" is both, "or on any" is either:

| Text | Cron spec | Runs |
|---|---|---|
| `on the 13th of the month when it falls on Friday` | `0 0 13 * 5` | Friday the 13th |
| `on the 13th of the month or on any Friday` | `0 0 13 * 5` | The 13th, and every Friday |

The same spec has another meaning with each parser, so the text has to say what
the parser inside does. A text that says the other is an error, and never a
schedule on other days:

| Parser inside | "or on any" | "when it falls on" |
|---|---|---|
| Without `DowOrDom` | `cron.ErrOptionRequired`, naming `DowOrDom` | Read |
| With `DowOrDom` | Read | `human.ErrNoCronForm`, except as below |
| With `DowOrDom` and `StepWildcard` | Read | Read when a field has a star step, as below |

With `StepWildcard`, a field that starts with a star step, as `*/2` does, means
both days again. So a choice of both days can be written when the days of one
field contain a star step from the field's first value: the 1st, 3rd, 5th, … 31st
(`*/2`), the 1st and 31st (`*/30`), or Sunday alone (`*/7`). The reader writes
that step first and the other days behind it: "on the 1st, 6th, and 31st of the
month when it falls on Monday" is `0 0 */30,6 * 1`, and "on the 1st of the month
when it falls on Sunday" is `0 0 1 * */7`. "on the 1st of the month when it falls
on Monday" has no star step in either field, so it is `human.ErrNoCronForm`: no
star step of the day of the month gives the 1st alone, as a step is at most 30.
With `LenientSteps` too, a step can be longer, and that text is `0 0 */31 * 1`.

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

An interval as long as a unit can start over in that unit: "every 60 minutes,
starting over each hour" is `0 * * * *`, as "every 60 minutes" and "every hour" are.
Two can't: "every 7 days", which is not read as "every week", and "every day", which
is a choice of days.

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

## Descriptions read back

`DescribeSpec` writes a spec in English. The package reads the descriptions that
have the forms on this page and the forms of times below, with the mark in front,
the shift from UTC of a zone named after a city included: "at 9 am every day New
York time, 5 hours behind UTC, 4 hours from March to November". The shift has no
effect, as the zone says it. A zone that has no area in the tz database, such as
`Japan`, is not read from a description ("Japan time"); write "Tokyo time" or
`TZ=Japan`.

The wording of `DescribeSpec` for times, days, months and years reads back: a
description gives a spec with the same runs as the spec it describes. The times
come first, then the days and years.

| Text | Cron spec |
|---|---|
| `at minutes 0 thru 10 and 50 thru 59 past the hour` | `0-10,50-59 * * * *` |
| `at minutes 0, 7, 14, … 56 past the hour (every 7 minutes, starting over each hour)` | `*/7 * * * *` |
| `at 5 seconds within minute 30 in every hour` | `5 30 * * * *` |
| `every second for minutes 0 and 30 in every hour` | `* 0,30 * * * *` |
| `at 5 seconds past the top of every hour` | `5 0 * * * *` |
| `every minute during the 9 am hour` | `* 9 * * *` |
| `at the top of the hours of midnight, 6 am, noon, and 6 pm in every day` | `0 */6 * * *` |
| `at 30 minutes past every hour from 9 am thru 5 pm every day` | `30 9-17 * * *` |
| `every minute from 9 am thru 5:59 pm every day` | `* 9-17 * * *` |
| `from 9 am thru 5:30 pm every day, at minutes 0 and 30 past each hour` | `0,30 9-17 * * *` |
| `at 30 minutes past every hour from midnight thru 5 am and at 11:30 pm every day` | `30 0-5,23 * * *` |
| `at 12:30 am and at 30 minutes past every hour from 6 pm thru 11 pm every day` | `30 0,18-23 * * *` |
| `every 2 hours starting at 12:30 am in every day` | `30 */2 * * *` |
| `every 2 hours from 9:15 am thru 11:15 pm in every day` | `15 9-23/2 * * *` |
| `every 2 hours from midnight thru 10 am and at 10 pm in every day` | `0 0,2,4,6,8,10,22 * * *` |
| `at minutes 0, 15, 30, and 45 every 2 hours starting with the midnight hour in every day` | `*/15 */2 * * *` |
| `every minute every 3 hours from the 1 am hour thru the 10 pm hour in every day` | `* 1-22/3 * * *` |

A range takes "thru", "through" or "to", and the comma in front of "and" can be
left out. A range whose end comes before its start goes on past the end of the
hour or the day: "at minutes 50 thru 10 past the hour" is `0-10,50-59 * * * *`,
and "every minute from 5 pm thru 9:59 am" runs through the night when the text
names no day, month or year. Beside a day, a month or a year, a range of hours
past midnight is an error: a cron spec runs the hours after midnight on the days
it names, so "every minute from 5 pm thru 9:59 am on Monday" could be Monday night
or the two ends of Monday. Write the two ranges: "every minute from midnight thru
9:59 am and 5 pm thru 11:59 pm on Monday".

A range of minutes past the end of the hour is an error in the same way, beside a
choice of hours, days, months or years: "at minutes 50 thru 10 during the 9 am
hour" could be 9:50 thru 10:10 or the two ends of the hour. Write "at minutes 0
thru 10 and 50 thru 59 during the 9 am hour" for the two ends. So is a range of
seconds past the end of the minute, beside a choice of minutes, hours, days,
months or years: "at seconds 50 thru 10 within minute 30".

After "every hour" and in an hour step, a range from an hour to the same hour is
that one hour: "at the top of every hour from 9 am thru 9 am" and "every 2 hours
from 9 am thru 9 am" run at 9 am. After "every minute", the range of one hour ends
at its last run: "every minute from 9 am thru 9:59 am".

The clock times of ranges, steps and single runs are written as after "at":
"every minute from 9:00 thru 17:59" is `* 9-17 * * *`. As after "at", a time
such as "9:00" beside one with "am" or "pm" could be one of two, and is an error:
"every minute from 9:00 thru 5:59 pm". So is such a time in a range past midnight,
as in "every minute from 9:00 thru 5:59" and "every minute from noon thru 5:59",
unless the other end is in digits that only a 24-hour clock has: "every minute
from 22:00 thru 5:59" and "every minute from 9:00 thru 0:59" run past midnight,
and "9:00 thru midnight" is an error. In a list of ranges, so is such a time at the
start of a range that comes before the start of the range in front of it, as in
"every minute from 9:00 thru 11:59 and 1:00 thru 5:59", unless a range in front of
it or its own end has such digits: "every minute from 9:00 thru 17:59 and 1:00 thru
5:59" is `* 1-5,9-17 * * *`.
An hour by name has "am" or "pm": "the 5 pm hour", not "the 17:00 hour".
"in every day" behind the hours is a choice of days, so "on Monday" beside it is an
error.

An ellipsis carries on the step of the values in front of it up to the last
value: "at minutes 0, 7, 14, … 56" is every 7 minutes. The values in front of it
have to rise evenly, and the last value has to be on the step, or the list is an
error, as in "at minutes 0, 7, 15, … 56". Three dots, "...", are read as "…".

A note in parentheses, such as "(every 7 minutes, starting over each hour)", has
to match the list it is about: "at minutes 0, 15, 30, and 45 past the hour (every
7 minutes)" is an error. The note can come right after the time, or after the
clauses that follow it: "at minutes 0, 15, 30, and 45 past the hour UTC (every
15 minutes)". Of the times, only one like those in the table above takes a note:
"at 9 am (every 7 minutes)" is an error. Days and years take notes of their own,
below.

The ends of a range are the first and the last run in their hours: "every minute
from 9 am thru 5:59 pm", "at the top of every hour from 9 am thru 5 pm". When
the seconds are named within every minute, an end can leave them out: "at
seconds 0 and 30 within every minute from 9 am thru 5:59 pm". A range whose end
is not a run, as in "every minute from 9 am thru 5:30 pm", has no cron spec,
because a cron spec runs at each of its minutes in each of its hours. The same
goes for a single run beside a range at another minute or second: "at 12:15 am
and at 30 minutes past every hour from 6 pm thru 11 pm" needs two schedules.

A repeat or a list of times takes no range of hours: "every 15 minutes from 9 am
to 5 pm" and "at 9 am from 9 am thru 5 pm" are errors. Name the minutes instead,
as in "at minutes 0, 15, 30, and 45 in every hour from 9 am thru 5 pm".

An hour step takes its minute and second from its clock times, which all have to
have the same ones: "every 2 hours from 9:15 am thru 11:30 pm" is an error. Each
range of the step runs from its own start, and its end has to be a run of the
step: "every 2 hours from 1 am thru 5 am and 8 pm thru 10 pm" runs at 1, 3 and 5
am and at 8 and 10 pm, while "every 2 hours from 9 am thru 10 am" has no cron
spec. "every hour" with a range is a step of one hour: "every hour from 9 am thru
5 pm" is `0 9-17 * * *`, as "every 1 hours from 9 am thru 5 pm" is.

"starting at" and "starting with" run the step all day, and a cron spec starts
it again each day, so the runs have to stay the same number of hours apart over
midnight: the step goes into 24 evenly, and the start is less than one step after
midnight. "every 2 hours starting at 1:30 am" is `30 1-23/2 * * *`; "every 2 hours
starting at 4 am" and "every 5 hours starting at midnight" have no cron spec.
Name the last run instead, as in "every 3 hours from 5 am thru 11 pm".

A step by hour name, "starting with the midnight hour" or "from the 1 am hour
thru the 10 pm hour", needs minutes or seconds in front of it, which say when in
each of its hours it runs: "at the top of every 2 hours starting with the
midnight hour". "every 2 hours" alone is still `0 */2 * * *`.

The days of a description are those in the table of days and months, read as
there: "at 12 am on the 1st, 3rd, 5th, … 31st of the month when it falls on
Monday (every 2 days, starting over each month); the 29th and 31st run only in
months that have them" is `0 0 */2 * 1`, for a parser with `DowOrDom` and
`StepWildcard`. How the parser joins the two day fields is in "Both day fields".

A note after the days or the years has to match them, as one after the times
does: "on the 1st, 3rd, 5th, … 31st of the month (every 2 days, starting over each
month)" and "in years 2027, 2034, 2041, … 2097 (every 7 years)" are read, and "on
the 1st and 15th of the month (every 2 days)" is `human.ErrNoteMismatch`.

A description of days that some months lack ends with a clause about them: "on the
31st of the month; the 31st runs only in months that have one", "the 29th and 31st
run only in months that have them", and for a number of days before the last day,
"30 days before the last day of the month; it runs only in months of 31 days" or
"29 days before the last day of the month; it runs only in months of 30 days or
more". The clause is read and checked, and does not change the schedule, which is
that of the days in front of it. Text without the clause is read the same, and the
clause can name some of the days. A clause that does not fit is
`human.ErrNoteMismatch`: one about a day the schedule does not have, as in "on the
30th of the month; the 31st runs only in months that have one", one about a day
that every month has, as in "the 15th runs only in months that have one", or one
with the wrong number of days in a month, as in "30 days before the last day of
the month; it runs only in months of 30 days or more".

Some descriptions do not read back yet:

- the ones that name a fixed value for the hash key `H`: "at a fixed minute past
  the hour; the hash key fixes the minute", "at 9 am on 3 or 4 days in every week,
  2 days apart, starting from a fixed day; the hash key fixes the day";
- the notes on an `@every` interval, such as "(written as 30s, rounded up to the
  1m minimum)", and an interval with a part of a second, "every 500ms from when
  scheduling started";
- "only when triggered", for `@triggered`;
- "never runs", for a spec that no date satisfies;
- a description given field by field, for a combination that has no wording:
  "minute H/15,H/20, hour *, day of month *, month *, day of week *".

A marked text has the length limit of a spec, `cron.MaxSpecLength`, and a longer
one is `cron.ErrSpecTooLong`. A description is longer than its spec, so one over
1015 bytes does not read back. In practice that takes a long list of years that
are not evenly apart. The spec itself can be short: `0 0 1 1 * 2000-3000/2,2001`
stands for 502 years, and its description names most of them one by one.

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
| `human.ErrNoCronForm` | A schedule that no cron spec stands for, such as "when it falls on" under `DowOrDom` with no star step |
| `human.ErrNoteMismatch` | A note in parentheses that the list it is about doesn't follow, such as "(every 7 minutes)" after "at minutes 0, 15, 30, and 45"; or a clause on short months that is about a day the schedule doesn't have or that every month has, or gives the wrong number of days in a month |
| `human.ErrLanguageUnsupported` | A language mark other than `@lang-en`, such as `@lang-fr` |
| `human.ErrNoStandardFields` | The parser inside lacks a field: English needs minute, hour, day of the month, month and day of the week |

Kinds of package `cron` are used where they fit, such as `cron.ErrOutOfRange`,
`cron.ErrOptionRequired` and `cron.ErrTimeZoneUnknown`.

A text without the mark gets the cron parser's error.

## Grammar

```ebnf
// "x" literal, [x] optional, a | b choice, x+ one or more.

start:  "@lang-en" [prefix] clause+    // each kind of clause at most once, but the short clause
prefix: ("TZ=" | "CRON_TZ=") NAME
clause: [","] (time | days | month | year | repeat | origin | zone | note | short)   // note: after a time other than "at" list{clock}, days or years; short: after days

time:    "at" list{clock}
       | list{clock}                   // not one that starts with a number alone, such as 9
       | [["at"] clock "and"] parts    // the clock: a run beside "every hour from …"
       | step | span
clock:   "noon" | "midnight" | H [":" MM [":" SS]] half | H ":" MM [":" SS]
ampm:    "noon" | "midnight" | H [":" MM [":" SS]] half
half:    "am" | "pm" | "a.m." | "p.m."
days:    "daily" | "every" "day"
       | ["on" | "every"] ("weekday" | "weekdays" | "weekend" | "weekends")
       | ["on" | "every"] list{wday} [ofmonth]   // of the month: after a counted day only
       | ["on"] list{mday} [ofmonth] [join]
wday:    DAY [thru DAY] | list{["the"] NTH} DAY   // after "every", a counted day has "the"; no "the" behind an NTH in digits
mday:    ["the"] (ORD [thru ORD] | "first" "day" | "last" "day" | "last" "weekday"
                  | "weekday" "nearest" "the" ORD)
       | INT ("day" | "days") "before" "the" "last" "day"    // INT: 1 to 30
       | ORD ("," ORD)+ "," "…" ORD     // an ellipsis, "..." for "…"; or behind another item
join:    "when" "it" "falls" "on" list{wday} [ofmonth]   // the days in both fields
       | "or" "on" list{["any"] wday} [ofmonth]         // the days in either field; of the month: after a counted day only
ofmonth: "of" ["the" | "every"] "month"
month:   "in" list{MONTH [thru MONTH]}
year:    "in" "year" INT | "in" "years" list{INT [thru INT]}
       | "in" "years" INT ("," INT)+ "," "…" INT   // INT: 100 or more
short:   ";" "the" ORD "runs" "only" "in" "months" "that" "have" "one"
       | ";" "the" list{ORD} "run" "only" "in" "months" "that" "have" "them"   // two or more days
       | ";" ("it" | INT ("day" | "days") "before" "the" "last" "day") "runs" "only" "in" "months"
         "of" INT "days" ["or" "more"]      // behind the days; read and checked, not the schedule
repeat:  "every" ([INT | "other"] unit | DURATION)    // a Go duration: 90m, 1h30m
       | "hourly" | "weekly" | "monthly" | "yearly"
origin:  "starting" "over" "each" unit    // the next longer unit, or the one the interval is as long as, but not a week for 7 days
       | "from" "when" "scheduling" "started"
       | "from" "Unix" "epoch"
zone:    "UTC" | "GMT" | "in" NAME | ["in"] CITY "time"       // and the shift of a description
unit:    "second" | "minute" | "hour" | "day" | "week" | "month" | "year", or with an s
thru:    "thru" | "through" | "to"
list{x}: x, with commas, "and" or both between two of them

// times as descriptions give them: seconds, minutes, then hours
parts:    inner [hourjoin] [note]
        | top tophours [note]
inner:    secs within | "at" "minutes" values | "every" "minute"
        | "every" "second" ["for" minutes | within]
secs:     "at" INT ("second" | "seconds") | "at" "seconds" values
within:   "within" ("a" "minute" | "every" "minute" | minutes)
minutes:  "minute" INT | "minutes" values
top:      "at" "the" "top" "of" | "at" INT ("minute" | "minutes") "past"
        | secs "past" "the" "top" "of"
tophours: "the" "hour" | "every" "hour" [hourfrom] | hours | hourstep
        | hour "and" "every" "hour" "from" list{crange}
hourjoin: "past" "the" "hour" | "in" "every" "hour" [hourfrom] | "during" hours | hourstep
        | "during" hour "and" "in" "every" "hour" "from" list{crange}
        | "from" list{crange}                  // when the minutes are every minute
hours:    (hour ["and" hour] | "the" "hours" "of" list{ampm}) ["in" "every" "day"]   // three or more after "of"
hour:     "the" ampm "hour"                    // ampm on the hour
hourfrom: "from" list{crange} ["and" "at" clock | "and" ["during"] hour]   // "during" after "in every hour"
crange:   clock thru clock
step:     "every" INT "hours" ("starting" "at" clock | "at" clock "and" "from" list{crange}
                              | "from" list{crange} ["and" "at" clock]) ["in" "every" "day"] [note]
        | "every" "hour" "from" list{crange} ["and" "at" clock] ["in" "every" "day"] [note]
hourstep: "every" INT "hours" ("starting" "with" hour | "during" hour "and" "from" list{hour thru hour}
                              | "from" list{hour thru hour} ["and" "during" hour]) ["in" "every" "day"]
span:     "from" list{crange} ["every" "day"] "," spanparts "past" "each" "hour" [note]
spanparts: secs within | "at" "minutes" values | "every" "second" ("for" minutes | within)   // not "every minute"
values:   list{INT [thru INT]} | INT ("," INT)+ "," "…" INT     // "..." for "…"
note:     "(" ival [(";" ival)+] ")"
ival:     "every" [INT] ("second" | "minute" | "hour" | "day") ["," "starting" "over" "each" unit]   // or with an s
        | "every" [INT] "year"                 // or with an s

ORD:   1st … 31st
NTH:   "first" … "fifth" | 1st … 5th | "last"
DAY:   "Sunday" … "Saturday", in full, with an s, or cut to three letters
MONTH: "January" … "December", in full or cut to three letters
```
