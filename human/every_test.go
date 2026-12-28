// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func TestEvery(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser(), []specTest{
		{"every minute", "* * * * *"},
		{"every 1 minute", "* * * * *"},
		{"every 5 minutes", "*/5 * * * *"},
		{"every 5m", "*/5 * * * *"},
		{"every 60 seconds", "* * * * *"},
		{"every 5 minutes on weekdays", "*/5 * * * 1-5"},
		{"weekdays every 5 minutes in June", "*/5 * * 6 1-5"},
		{"every 5 minutes every day", "*/5 * * * *"},
		{"from Unix epoch every 7 minutes", "@every_aligned 7m"},
		{"from when scheduling started, every 7 minutes", "@every_start 7m"},
		{"starting over each hour, every 7 minutes", "*/7 * * * *"},
		{"every 5 minutes on the 1st", "*/5 * 1 * *"},
		{"every 5 minutes on the 13th of the month when it falls on Friday", "*/5 * 13 * 5"},
		{"monthly on the first Monday and the third Friday", "0 0 * * 1#1,5#3"},
		{"every hour", "0 * * * *"},
		{"hourly", "0 * * * *"},
		{"every 2 hours", "0 */2 * * *"},
		{"every other hour", "0 */2 * * *"},
		{"every 120 minutes", "0 */2 * * *"},
		{"every 2h", "0 */2 * * *"},
		{"every 24 hours", "0 0 * * *"},
		{"at the top of every hour", "0 * * * *"},
		{"at the top of the hour on Monday", "0 * * * 1"},
		{"at 15 minutes past the hour", "15 * * * *"},
		{"at 1 minute past every hour", "1 * * * *"},
		{"every second", "* * * * * *"},
		{"every second on Friday", "* * * * * 5"},
		{"every 30 seconds", "*/30 * * * * *"},
		{"every 7 minutes, starting over each hour", "*/7 * * * *"},
		{"every 7 minutes starting over each hour on Monday", "*/7 * * * 1"},
		{"every 5 hours, starting over each day", "0 */5 * * *"},
		{"every 7 seconds, starting over each minute", "*/7 * * * * *"},
		{"every 7 minutes from Unix epoch", "@every_aligned 7m"},
		{"every 7m from unix epoch", "@every_aligned 7m"},
		{"every 1h30m from when scheduling started", "@every_start 90m"},
		{"every 7 minutes from when scheduling started", "@every_start 7m"},
		{"every 5 minutes from when scheduling started", "@every_start 5m"},
		{"TZ=UTC every 7 minutes from Unix epoch", "CRON_TZ=UTC @every_aligned 7m"},
		{"weekly", "0 0 * * 0"},
		{"every week at noon", "0 12 * * 0"},
		{"weekly on Friday", "0 0 * * 5"},
		{"monthly", "0 0 1 * *"},
		{"every month", "0 0 1 * *"},
		{"monthly on the 15th at noon", "0 12 15 * *"},
		{"monthly on the third Friday", "0 0 * * 5#3"},
		{"every 2 months", "0 0 1 */2 *"},
		{"every other month", "0 0 1 */2 *"},
		{"every 2 months on the 15th", "0 0 15 */2 *"},
		{"every 5 months, starting over each year", "0 0 1 */5 *"},
		{"yearly", "0 0 1 1 *"},
		{"every year at 9 am", "0 9 1 1 *"},
		{"every 12 months", "0 0 1 1 *"},
		{"yearly in June", "0 0 1 6 *"},
		{"yearly on the 15th in June", "0 0 15 6 *"},
		{"every 12 months, starting over each year", "0 0 1 1 *"},
		{"yearly, starting over each year", "0 0 1 1 *"},
		{"every second, on Friday", "* * * * * 5"},
		{"every second New York time", "CRON_TZ=America/New_York * * * * * *"},
	})
}

// offered matches a text that an error offers.
var offered = regexp.MustCompile(`"(every [^"]*)"`)

func TestEveryUneven(t *testing.T) {
	t.Parallel()
	h := human.New(cron.FullParser())
	for _, tt := range []struct {
		repeat, rest string
		offers       []string
	}{
		{"every 7 minutes", "", []string{", starting over each hour", " from Unix epoch", " from when scheduling started"}},
		{"every 7m", "", []string{", starting over each hour", " from Unix epoch", " from when scheduling started"}},
		{"every 7 seconds", "", []string{", starting over each minute", " from Unix epoch", " from when scheduling started"}},
		{"every 5 hours", "", []string{", starting over each day", " from Unix epoch", " from when scheduling started"}},
		{"every 90 minutes", "", []string{" from Unix epoch", " from when scheduling started"}},
		{"every 1h30m", "", []string{" from Unix epoch", " from when scheduling started"}},
		{"every 36 hours", "", []string{" from Unix epoch", " from when scheduling started"}},
		{"every 5 months", "", []string{", starting over each year"}},
		// a zone goes with every offer, days, months and years only with a cron spec
		{"every 90 minutes", " New York time", []string{" from Unix epoch", " from when scheduling started"}},
		{"every 7 minutes", " on Monday", []string{", starting over each hour"}},
		{"every 7 minutes", " in June", []string{", starting over each hour"}},
		{"every 5 hours", " on the 15th in June", []string{", starting over each day"}},
		{"every 5 months", " at 9 am", []string{", starting over each year"}},
		{"every 90 minutes", " on Monday", nil},
		{"every 25 hours", " on Monday", nil},
		{"every 1h30m", " in June", nil},
		{"every 7 minutes", " in year 2027", []string{", starting over each hour"}},
	} {
		text := tt.repeat + tt.rest
		_, err := h.Parse(en(text))
		if !errors.Is(err, human.ErrUneven) {
			t.Errorf("%q: got %v", text, err)
			continue
		}
		_, after, writes := strings.Cut(err.Error(), ", write ")
		var got []string
		for _, m := range offered.FindAllStringSubmatch(after, -1) {
			if _, err := h.Parse(en(m[1] + tt.rest)); err != nil {
				t.Errorf("%q offers %q: %v", text, m[1], err)
			}
			got = append(got, strings.TrimPrefix(m[1], tt.repeat))
		}
		if !slices.Equal(got, tt.offers) || writes != (tt.offers != nil) {
			t.Errorf("%q: offers %q in %v", text, got, err)
		}
	}
}

func TestEveryErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every", human.ErrMissingWord, "every"},
		{"every 5", human.ErrMissingWord, "5"},
		{"every other", human.ErrMissingWord, "other"},
		{"every 5 minutes from", human.ErrMissingWord, "from"},
		{"every five minutes", human.ErrUnknownWord, "five"},
		{"every 5 fortnights", human.ErrUnknownWord, "fortnights"},
		{"every other Monday", human.ErrMisplacedWord, "Monday"},
		{"every second Friday", human.ErrMisplacedWord, "Friday"},
		{"every second week", human.ErrMisplacedWord, "week"},
		{"every second weekday", human.ErrMisplacedWord, "weekday"},
		{"every second weekend", human.ErrMisplacedWord, "weekend"},
		{"every second 15th", human.ErrMisplacedWord, "15th"},
		{"every second, 15th", human.ErrMisplacedWord, ","},
		{"every second last day", human.ErrMisplacedWord, "last"},
		{"every other second weekday", human.ErrMisplacedWord, "weekday"},
		{"every third Friday", human.ErrMisplacedWord, "third"},
		{"every 7 minutes, starting over each day", human.ErrMisplacedWord, "day"},
		{"every 90 minutes, starting over each hour", human.ErrUneven, "every 90 minutes"},
		{"every 18 months", human.ErrNoCronForm, "every 18 months"},
		{"every 2 years", human.ErrNoCronForm, "every 2 years"},
		{"every 1500ms", human.ErrNoCronForm, "1500ms"},
		{"every 250ms from Unix epoch", human.ErrNoCronForm, "250ms"},
		{"every 2M", human.ErrUnknownWord, "2M"},
		{"at 15 minutes past the hour from Unix epoch", human.ErrMisplacedWord, "from"},
		{"at the top of the hour from when scheduling started", human.ErrMisplacedWord, "from"},
		{"yearly on the last day", human.ErrMissingWord, "on the last day"},
		{"every 12 months on the 15th", human.ErrMissingWord, "on the 15th"},
		{"every 0 minutes", cron.ErrStepNotPositive, "0"},
		{"every 0s", cron.ErrStepNotPositive, "0s"},
		{"every 99999999999999999999 minutes", cron.ErrOutOfRange, "99999999999999999999"},
		{"every 999999999999 weeks", cron.ErrOutOfRange, "999999999999"},
		// also where an int has 32 bits, and the limit is the largest one
		{"every 99999999999999999999 seconds from Unix epoch", cron.ErrOutOfRange, "99999999999999999999"},
		{"every 5x", human.ErrUnknownWord, "5x"},
		{"every month from Unix epoch", human.ErrMisplacedWord, "from Unix epoch"},
		{"daily from Unix epoch", human.ErrMisplacedWord, "from"},
		{"at 15 minutes after the hour", human.ErrUnknownWord, "after"},
		{"at the top of the day", human.ErrMisplacedWord, "day"},
		{"at 60 minutes past the hour", cron.ErrOutOfRange, "60"},
	})
	checkErrors(t, cron.StandardParser(), []errorTest{
		{"every 30 seconds", cron.ErrOptionRequired, "every 30 seconds"},
	})
}

// TestClausesThatClash verifies that no clause is dropped when two don't fit.
func TestClausesThatClash(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 5 minutes at 9 am", human.ErrMisplacedWord, "at 9 am"},
		{"at noon hourly", human.ErrMisplacedWord, "at noon"},
		{"every 5 minutes every hour", human.ErrMisplacedWord, "every hour"},
		{"every 5 minutes from Unix epoch on Monday", human.ErrMisplacedWord, "on Monday"},
		{"every 5 minutes from Unix epoch in June", human.ErrMisplacedWord, "in June"},
		{"every 5 minutes from Unix epoch every day", human.ErrMisplacedWord, "every day"},
		{"every 5 minutes from Unix epoch at noon", human.ErrMisplacedWord, "at noon"},
		{"weekly on the 15th", human.ErrMisplacedWord, "on the 15th"},
		{"weekly daily", human.ErrMisplacedWord, "daily"},
		{"monthly on Monday", human.ErrMisplacedWord, "on Monday"},
		{"yearly on Monday", human.ErrMisplacedWord, "on Monday"},
		{"every 2 months in June", human.ErrMisplacedWord, "in June"},
		{"monthly on Monday and the third Friday", human.ErrMisplacedWord, "on Monday and the third Friday"},
		{"yearly on Monday and the third Friday in June", human.ErrMisplacedWord, "on Monday and the third Friday"},
		{"weekly on Monday and the third Friday", human.ErrMisplacedWord, "on Monday and the third Friday"},
		{"weekly on the 1st of the month when it falls on Monday", human.ErrMisplacedWord, "on the 1st of the month when it falls on Monday"},
	})
	// a repeat is checked before how the parser joins the days
	for _, options := range []cron.ParseOption{0, cron.DowOrDom, cron.DowOrDom | cron.StepWildcard} {
		checkErrors(t, cron.MustNewParser(standardFields|options), []errorTest{
			{"weekly on the 1st of the month when it falls on Monday", human.ErrMisplacedWord, "on the 1st of the month when it falls on Monday"},
			{"monthly on the 13th of the month when it falls on Friday", human.ErrMisplacedWord, "on the 13th of the month when it falls on Friday"},
			{"monthly on the 1st or on any Monday", human.ErrMisplacedWord, "on the 1st or on any Monday"},
		})
	}
}

// TestNamedHourly verifies a text in English in a named job, which the
// scheduler reads with ParseNamed.
func TestNamedHourly(t *testing.T) {
	t.Parallel()
	c := cron.New(cron.WithParser(human.New(cron.FullParser())), cron.WithLocation(time.UTC))
	id, err := c.AddFunc(en("Hourly"), func() {}, cron.WithName("job-a"))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Entry(id).Schedule.Next(time.Now()).Minute(); got != 0 {
		t.Errorf("runs at minute %d, want 0", got)
	}
}

// TestEveryCountTooLarge verifies that a number of seconds that doesn't fit in
// an int is an error, not a count cut short. Only an int of 32 bits reaches it.
func TestEveryCountTooLarge(t *testing.T) {
	t.Parallel()
	if strconv.IntSize > 32 {
		t.Skip("every duration's seconds fit in a 64-bit int")
	}
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 2147483648 seconds from Unix epoch", cron.ErrOutOfRange, "2147483648"},
		{"every 4294967296s", cron.ErrOutOfRange, "4294967296s"},
		{"every 4294967300s", cron.ErrOutOfRange, "4294967300s"},
	})
}
