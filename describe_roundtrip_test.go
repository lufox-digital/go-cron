// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// roundTripExempt names the goldens whose description does not read back yet,
// by description, with the reason. A golden on it that reads back fails the
// test, so the list cannot go stale.
var roundTripExempt = map[string]string{
	// H
	"1 or 2 runs in every day, at 4 pm and the top of a fixed hour; the hash key fixes the hour":                                                                                                                       "H",
	"1 or 2 runs in every day, at 9 am and the top of a fixed hour on Monday; the hash key fixes the hour":                                                                                                             "H",
	"1 or 2 runs in every day, at 9 am and the top of a fixed hour; the hash key fixes the hour":                                                                                                                       "H",
	"1 or 2 runs in every day, at the top of a fixed hour and a fixed hour between the hours of midnight and 5 am; the hash key fixes both hours":                                                                      "H",
	"1 or 2 runs in every day, at the top of a fixed hour between the hours of 11 am and 11 pm and a fixed hour between the hours of 11 am and 10 pm; the hash key fixes both hours":                                   "H",
	"1 or 2 runs in every hour during the 9 am hour, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes":                                                                   "H",
	"1 or 2 runs in every hour during the midnight hour and from 2 am thru 11 pm, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes":                                      "H",
	"1 or 2 runs in every hour during the midnight hour, at a fixed minute and a fixed minute between minutes 0 and 29 on a fixed day of the month; the hash key fixes both minutes and the day":                       "H",
	"1 or 2 runs in every hour from 9 am thru 5 pm, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes":                                                                    "H",
	"1 or 2 runs in every hour from midnight thru 5 am and during the 11 pm hour, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes":                                      "H",
	"1 or 2 runs in every hour, 40 minutes apart, starting from a fixed minute, every 2 hours starting with the midnight hour in every day; the hash key fixes the minute":                                             "H",
	"1 or 2 runs in every hour, 40 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                                         "H",
	"1 or 2 runs in every hour, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes":                                                                                        "H",
	"1 or 2 runs in every hour, at a fixed minute between minutes 0 and 9 and a fixed minute between minutes 5 and 29; the hash key fixes both minutes":                                                                "H",
	"1 or 2 runs in every hour, at the top of the hour and a fixed minute past it; the hash key fixes the minute":                                                                                                      "H",
	"1 or 2 runs in every minute between seconds 50 and 10, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                             "H",
	"1 or 2 runs in every minute, at a fixed second and a fixed second between seconds 0 and 29; the hash key fixes both seconds":                                                                                      "H",
	"2 runs in every day, at the top of a fixed hour between the hours of 1 am and 5 am and a fixed hour between the hours of 8 pm and 11 pm; the hash key fixes both hours":                                           "H",
	"2 runs in every hour, at a fixed minute between minutes 0 and 9 and a fixed minute between minutes 20 and 29; the hash key fixes both minutes":                                                                    "H",
	"3 runs in every hour between minutes 0 and 29, 10 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                     "H",
	"3 runs in every minute between seconds 0 and 29, 10 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                   "H",
	"30 runs in every hour, 2 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                                              "H",
	"4 or 5 runs in every hour between minutes 50 and 10, 5 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                "H",
	"4 or 5 runs in every hour, at the top of the hour and every 15 minutes starting from a fixed minute; the hash key fixes the minute":                                                                               "H",
	"4 runs in every hour during the 9 am hour and the 5 pm hour, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                       "H",
	"4 runs in every hour during the hours of midnight, 6 am, noon, and 6 pm, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                           "H",
	"4 runs in every hour during the midnight hour and from 6 pm thru 11 pm, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                            "H",
	"4 runs in every hour from 9 am thru 5 pm, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                          "H",
	"4 runs in every hour from midnight thru 5 am and 8 pm thru 11 pm, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                  "H",
	"4 runs in every hour from midnight thru 5 am and during the 11 pm hour, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                            "H",
	"4 runs in every hour, 15 minutes apart, starting from a fixed minute, every 2 hours from the midnight hour thru the 10 am hour and the 8 pm hour thru the 10 pm hour in every day; the hash key fixes the minute": "H",
	"4 runs in every hour, 15 minutes apart, starting from a fixed minute, every 2 hours starting with the midnight hour in every day; the hash key fixes the minute":                                                  "H",
	"4 runs in every hour, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute":                                                                                                              "H",
	"4 runs in every minute during the 9 am hour, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                       "H",
	"4 runs in every minute from 9 am thru 5:59 pm, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                     "H",
	"4 runs in every minute, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                                            "H",
	"4 runs past the top of every hour, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                                 "H",
	"4 runs within minute 5 in every hour, 15 seconds apart, starting from a fixed second; the hash key fixes the second":                                                                                              "H",
	"8 or 9 runs in every hour, 7 minutes apart, starting from a fixed minute, every 2 hours starting with the midnight hour in every day; the hash key fixes the minute":                                              "H",
	"at 12 am on a fixed day of the month or on any Monday; the hash key fixes the day":                                                                                                                                "H",
	"at 12 am on a fixed day of the month when it falls on Monday; the hash key fixes the day":                                                                                                                         "H",
	"at 12 am on the 1st of the month or on any Monday and a fixed day of the week; the hash key fixes the day":                                                                                                        "H",
	"at 12 am on the 1st of the month or on any Sunday and a fixed day of the week; the hash key fixes the day":                                                                                                        "H",
	"at 30 minutes past the hour, 4 runs in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                         "H",
	"at 9 am on 2 days in every week between Friday and Monday, 2 days apart, starting from a fixed day; the hash key fixes the day":                                                                                   "H",
	"at 9 am on 2 or 3 days in every week between Monday and Friday, 2 days apart, starting from a fixed day; the hash key fixes the day":                                                                              "H",
	"at 9 am on 3 or 4 days in every week, 2 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                        "H",
	"at 9 am on Monday and a fixed day of the week; the hash key fixes the day":                                                                                                                                        "H",
	"at 9 am on a fixed day of the month between the 1st and 15th when it falls on Monday thru Friday; the hash key fixes the day":                                                                                     "H",
	"at 9 am on a fixed day of the week between Friday and Monday; the hash key fixes the day":                                                                                                                         "H",
	"at 9 am on a fixed day of the week between Friday and Sunday; the hash key fixes the day":                                                                                                                         "H",
	"at 9 am on a fixed day of the week between Monday and Friday; the hash key fixes the day":                                                                                                                         "H",
	"at 9 am on a fixed day of the week between Saturday and Monday; the hash key fixes the day":                                                                                                                       "H",
	"at 9 am on a fixed day of the week between Saturday and Sunday; the hash key fixes the day":                                                                                                                       "H",
	"at 9 am on a fixed day of the week; the hash key fixes the day":                                                                                                                                                   "H",
	"at a fixed minute at a fixed hour every day; the hash key fixes the minute and the hour":                                                                                                                          "H",
	"at a fixed minute at a fixed hour on a fixed day of the month when it falls on a fixed day of the week; the hash key fixes the minute, the hour, and both days":                                                   "H",
	"at a fixed minute between minutes 0 and 29 at a fixed hour between the hours of 9 am and 5 pm every day; the hash key fixes the minute and the hour":                                                              "H",
	"at a fixed minute between minutes 0 and 29 during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the minute and the hour":                                                    "H",
	"at a fixed minute between minutes 0 and 29 during the 9 am hour every day; the hash key fixes the minute":                                                                                                         "H",
	"at a fixed minute between minutes 0 and 29 past every hour from midnight thru 5 am and the 11 pm hour every day; the hash key fixes the minute":                                                                   "H",
	"at a fixed minute between minutes 0 and 29 past the hour; the hash key fixes the minute":                                                                                                                          "H",
	"at a fixed minute during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the minute and the hour":                                                                             "H",
	"at a fixed minute during the 9 am hour and the 5 pm hour every day; the hash key fixes the minute":                                                                                                                "H",
	"at a fixed minute during the 9 am hour every day, either minute 0 or between minutes 50 and 59; the hash key fixes the minute":                                                                                    "H",
	"at a fixed minute during the 9 am hour every day; the hash key fixes the minute":                                                                                                                                  "H",
	"at a fixed minute during the 9 am hour on Monday thru Friday; the hash key fixes the minute":                                                                                                                      "H",
	"at a fixed minute during the 9 am hour on a fixed day of the month; the hash key fixes the minute and the day":                                                                                                    "H",
	"at a fixed minute during the 9 am hour on the 1st of the month; the hash key fixes the minute":                                                                                                                    "H",
	"at a fixed minute during the hours of 9 am, 11 am, 1 pm, 3 pm, and 5 pm every day; the hash key fixes the minute":                                                                                                 "H",
	"at a fixed minute during the hours of midnight, 6 am, noon, and 6 pm in every day; the hash key fixes the minute":                                                                                                 "H",
	"at a fixed minute during the midnight hour on a fixed day of the month when it falls on a fixed day of the week; the hash key fixes the minute and both days":                                                     "H",
	"at a fixed minute every 2 hours starting with the midnight hour in every day; the hash key fixes the minute":                                                                                                      "H",
	"at a fixed minute every 3 hours from the 1 am hour thru the 10 pm hour in every day; the hash key fixes the minute":                                                                                               "H",
	"at a fixed minute past every hour from 9 am thru 5 pm every day; the hash key fixes the minute":                                                                                                                   "H",
	"at a fixed minute past every hour from midnight thru 5 am and 8 pm thru 11 pm every day; the hash key fixes the minute":                                                                                           "H",
	"at a fixed minute past every hour from midnight thru 5 am and the 11 pm hour every day; the hash key fixes the minute":                                                                                            "H",
	"at a fixed minute past the hour on the 30th of the month, either minute 0 or between minutes 50 and 59; the 30th runs only in months that have one; the hash key fixes the minute":                                "H",
	"at a fixed minute past the hour, either between minutes 0 and 10 or between minutes 50 and 59 Berlin time, 1 hour ahead of UTC, 2 hours from March to October; the hash key fixes the minute":                     "H",
	"at a fixed minute past the hour, either between minutes 0 and 10 or between minutes 50 and 59; the hash key fixes the minute":                                                                                     "H",
	"at a fixed minute past the hour, either between minutes 0 and 5 or minute 59; the hash key fixes the minute":                                                                                                      "H",
	"at a fixed minute past the hour, either minute 0 or between minutes 50 and 59; the hash key fixes the minute":                                                                                                     "H",
	"at a fixed minute past the hour; the hash key fixes the minute":                                                                                                                                                   "H",
	"at a fixed minute past the midnight hour and every hour from 6 pm thru 11 pm every day; the hash key fixes the minute":                                                                                            "H",
	"at a fixed minute, either minute 0 or between minutes 50 and 59, past the hour on a fixed day of the month; the hash key fixes the minute and the day":                                                            "H",
	"at a fixed second and a fixed minute during the 9 am hour every day; the hash key fixes the second and the minute":                                                                                                "H",
	"at a fixed second at 9 am every day; the hash key fixes the second":                                                                                                                                               "H",
	"at a fixed second at 9:30 am and 5:30 pm every day; the hash key fixes the second":                                                                                                                                "H",
	"at a fixed second at the top of a fixed hour every day; the hash key fixes the second and the hour":                                                                                                               "H",
	"at a fixed second between seconds 0 and 29 within a minute; the hash key fixes the second":                                                                                                                        "H",
	"at a fixed second past the top of every hour; the hash key fixes the second":                                                                                                                                      "H",
	"at a fixed second within a fixed minute during the midnight hour and in every hour from 7 am thru 11 pm every day; the hash key fixes the second and the minute":                                                  "H",
	"at a fixed second within a fixed minute in every hour from midnight thru 5 am and during the 11 pm hour every day; the hash key fixes the second and the minute":                                                  "H",
	"at a fixed second within a fixed minute in every hour; the hash key fixes the second and the minute":                                                                                                              "H",
	"at a fixed second within a minute, either between seconds 0 and 10 or between seconds 50 and 59; the hash key fixes the second":                                                                                   "H",
	"at a fixed second within a minute; the hash key fixes the second":                                                                                                                                                 "H",
	"at a fixed second within every minute during the 9 am hour; the hash key fixes the second":                                                                                                                        "H",
	"at a fixed second within every minute from 9 am thru 5:59 pm every day; the hash key fixes the second":                                                                                                            "H",
	"at a fixed second within minute 30 in every hour from 9 am thru 5 pm every day; the hash key fixes the second":                                                                                                    "H",
	"at a fixed second within minute 30 in every hour; the hash key fixes the second":                                                                                                                                  "H",
	"at a fixed second within minute 5 in every hour; the hash key fixes the second":                                                                                                                                   "H",
	"at a fixed second within minutes 0 and 30 in every hour; the hash key fixes the second":                                                                                                                           "H",
	"at a fixed second within minutes 0, 7, 14, … 56 in every hour on the 1st, 3rd, 5th, … 31st of the month (every 7 minutes, starting over each hour; every 2 days, starting over each month), either between seconds 0 and 5 or second 59; the 29th and 31st run only in months that have them; the hash key fixes the second": "H",
	"at midnight every day in 2 or 3 months in every year between December and October, 4 months apart, starting from a fixed month; the hash key fixes the month":                                                                                                                                                                "H",
	"at midnight on 1 or 2 days in every month between days 1st and 2nd or 31st, 2 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                             "H",
	"at midnight on 1 or 2 days in months between days 1st and 5th or 25th and 31st, 7 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                         "H",
	"at midnight on 1 or 2 days in months between days 29th and 31st, 2 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                                        "H",
	"at midnight on 1 or 2 days in months, 30 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                                                                  "H",
	"at midnight on 1 or 2 days of the month between days 28th and 30th, 2 days apart, starting from a fixed day in a fixed month in year 2027; the hash key fixes the day and the month":                                                                                                                                         "H",
	"at midnight on 1 or 2 days of the month between days 28th and 30th, 2 days apart, starting from a fixed day in a fixed month in year 2028; the hash key fixes the day and the month":                                                                                                                                         "H",
	"at midnight on 1 or 2 days of the month, 30 days apart, starting from a fixed day in 2 months in every year, 6 months apart, starting from a fixed month; the hash key fixes the day and the month":                                                                                                                          "H",
	"at midnight on 1 or 2 days of the month, 30 days apart, starting from a fixed day in February and December; the hash key fixes the day":                                                                                                                                                                                      "H",
	"at midnight on 10 or 11 days of the month, 3 days apart, starting from a fixed day in December and a fixed month in year 2032; the hash key fixes the day and the month":                                                                                                                                                     "H",
	"at midnight on 14 or 15 days of the month, 2 days apart, starting from a fixed day in February; the hash key fixes the day":                                                                                                                                                                                                  "H",
	"at midnight on 2 or 3 days of the month, 10 days apart, starting from a fixed day in February and April; the hash key fixes the day":                                                                                                                                                                                         "H",
	"at midnight on 2 or 3 days of the month, 10 days apart, starting from a fixed day in February; the hash key fixes the day":                                                                                                                                                                                                   "H",
	"at midnight on 2 or 3 days of the month, 15 days apart, starting from a fixed day in January; the hash key fixes the day":                                                                                                                                                                                                    "H",
	"at midnight on 2 to 4 days in every month, 10 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                                                             "H",
	"at midnight on 3 days in every month between days 1st and 15th, 5 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                                         "H",
	"at midnight on 3 days of the month, 10 days apart, starting from a fixed day in April; the hash key fixes the day":                                                                                                                                                                                                           "H",
	"at midnight on 3 days of the month, 10 days apart, starting from a fixed day in a fixed month between April and June; the hash key fixes the day and the month":                                                                                                                                                              "H",
	"at midnight on 3 days of the month, 10 days apart, starting from a fixed day in a fixed month between February and March in year 2028; the hash key fixes the day and the month":                                                                                                                                             "H",
	"at midnight on 3 or 4 days in every month between days 1st and 24th or 29th and 31st, 7 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                   "H",
	"at midnight on 3 or 4 days of the month between days 1st and 24th or 29th and 31st, 7 days apart, starting from a fixed day in December; the hash key fixes the day":                                                                                                                                                         "H",
	"at midnight on 3 or 4 days of the month, 10 days apart, starting from a fixed day in a fixed month between April and June; the hash key fixes the day and the month":                                                                                                                                                         "H",
	"at midnight on 4 or 5 days in every month, 7 days apart, starting from a fixed day; the hash key fixes the day":                                                                                                                                                                                                              "H",
	"at midnight on 4 or 5 days of the month, 7 days apart, starting from a fixed day in December; the hash key fixes the day":                                                                                                                                                                                                    "H",
	"at midnight on a fixed day of the month between the 1st and 15th; the hash key fixes the day":                                                                                                                                                                                                                                "H",
	"at midnight on a fixed day of the month between the 1st and 5th or the 25th and 31st; the hash key fixes the day":                                                                                                                                                                                                            "H",
	"at midnight on a fixed day of the month between the 28th and 30th in February; the hash key fixes the day":                                                                                                                                                                                                                   "H",
	"at midnight on a fixed day of the month between the 29th and 30th in a fixed month between February and March in year 2027; the hash key fixes the day and the month":                                                                                                                                                        "H",
	"at midnight on a fixed day of the month between the 29th and 31st in February; the hash key fixes the day":                                                                                                                                                                                                                   "H",
	"at midnight on a fixed day of the month between the 30th and 31st in February and April; the hash key fixes the day":                                                                                                                                                                                                         "H",
	"at midnight on a fixed day of the month between the 30th and 31st in a fixed month between February and March; the hash key fixes the day and the month":                                                                                                                                                                     "H",
	"at midnight on a fixed day of the month in April; the hash key fixes the day":                                                                                                                                                                                                                                                "H",
	"at midnight on a fixed day of the month in February and April, either the 1st or between the 10th and 31st; the hash key fixes the day":                                                                                                                                                                                      "H",
	"at midnight on a fixed day of the month in February in year 2027; the hash key fixes the day":                                                                                                                                                                                                                                "H",
	"at midnight on a fixed day of the month in February; the hash key fixes the day":                                                                                                                                                                                                                                             "H",
	"at midnight on a fixed day of the month in a fixed month; the hash key fixes the day and the month":                                                                                                                                                                                                                          "H",
	"at midnight on a fixed day of the month when it falls on a fixed day of the week; the hash key fixes both days":                                                                                                                                                                                                              "H",
	"at midnight on a fixed day of the month, either between the 1st and 5th or on the 31st; the hash key fixes the day":                                                                                                                                                                                                          "H",
	"at midnight on a fixed day of the month, either the 1st or between the 10th and 31st; the hash key fixes the day":                                                                                                                                                                                                            "H",
	"at midnight on a fixed day of the month; the hash key fixes the day":                                                                                                                                                                                                                                                         "H",
	"at midnight on the 1st and a fixed day of the month; the hash key fixes the day":                                                                                                                                                                                                                                             "H",
	"at midnight on the 1st of the month in 2 months in every year between November and February, 2 months apart, starting from a fixed month; the hash key fixes the month":                                                                                                                                                      "H",
	"at midnight on the 1st of the month in 2 or 3 months in every year, 5 months apart, starting from a fixed month; the hash key fixes the month":                                                                                                                                                                               "H",
	"at midnight on the 1st of the month in 3 months in every year between January and June, 2 months apart, starting from a fixed month; the hash key fixes the month":                                                                                                                                                           "H",
	"at midnight on the 1st of the month in 4 months in every year, 3 months apart, starting from a fixed month; the hash key fixes the month":                                                                                                                                                                                    "H",
	"at midnight on the 1st of the month in January and a fixed month; the hash key fixes the month":                                                                                                                                                                                                                              "H",
	"at midnight on the 1st of the month in a fixed month between December and February; the hash key fixes the month":                                                                                                                                                                                                            "H",
	"at midnight on the 1st of the month in a fixed month between January and June; the hash key fixes the month":                                                                                                                                                                                                                 "H",
	"at midnight on the 1st of the month in a fixed month between November and February; the hash key fixes the month":                                                                                                                                                                                                            "H",
	"at midnight on the 1st of the month in a fixed month; the hash key fixes the month":                                                                                                                                                                                                                                          "H",
	"at midnight on the 1st of the month or on a fixed day of the week between Monday and Friday; the hash key fixes the day":                                                                                                                                                                                                     "H",
	"at midnight on the 1st of the month or on a fixed day of the week; the hash key fixes the day":                                                                                                                                                                                                                               "H",
	"at midnight on the 1st of the month when it falls on a fixed day of the week; the hash key fixes the day":                                                                                                                                                                                                                    "H",
	"at minute 30 at a fixed hour every day; the hash key fixes the hour":                                                                                                                                                                                                                                                         "H",
	"at minutes 0 and 30 at a fixed hour every day; the hash key fixes the hour":                                                                                                                                                                                                                                                  "H",
	"at minutes 0 and 30 during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                     "H",
	"at minutes 0 thru 30 during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                    "H",
	"at minutes 0, 15, 30, and 45 during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                            "H",
	"at minutes 0, 7, 14, … 56 at a fixed hour every day (every 7 minutes, starting over each hour); the hash key fixes the hour":                                                                                                                                                                                                 "H",
	"at minutes 0, 7, 14, … 56 past the hour on a fixed day of the month in years 2026, 2031, 2036, … 2056 (every 7 minutes, starting over each hour; every 5 years), either between the 1st and 5th or on the 31st; the hash key fixes the day":                                                                                  "H",
	"at the top of a fixed hour between the hours of 9 am and 5 pm every day; the hash key fixes the hour":                                                                                                                                                                                                                        "H",
	"at the top of a fixed hour every day; the hash key fixes the hour":                                                                                                                                                                                                                                                           "H",
	"at the top of the hour, 4 or 5 runs in every day, 5 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                    "H",
	"at the top of the hour, 4 runs in every day, 6 hours apart, starting from a fixed hour on Monday; the hash key fixes the hour":                                                                                                                                                                                               "H",
	"at the top of the hour, 4 runs in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                         "H",
	"every minute during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                            "H",
	"every minute during 4 or 5 hours in every day, 5 hours apart, starting from a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                       "H",
	"every minute during a fixed hour between the hours of 9 am and 5 pm; the hash key fixes the hour":                                                                                                                                                                                                                            "H",
	"every minute during a fixed hour; the hash key fixes the hour":                                                                                                                                                                                                                                                               "H",
	// every note
	"every 1m from when scheduling started (written as 30s, rounded up to the 1m minimum)":     "every note",
	"every 1s from when scheduling started (written as -1h, rounded up to whole seconds)":      "every note",
	"every 1s from when scheduling started (written as 01.s.1s, cut to whole seconds)":         "every note",
	"every 1s from when scheduling started (written as 0s, rounded up to whole seconds)":       "every note",
	"every 1s from when scheduling started (written as 1.5s, cut to whole seconds)":            "every note",
	"every 1s from when scheduling started (written as 500ms, rounded up to the 1s minimum)":   "every note",
	"every 2s from when scheduling started (written as 1.7s, rounded up to whole seconds)":     "every note",
	"every 2s from when scheduling started (written as 500ms, rounded up to the 1.5s minimum)": "every note",
	"every 500ms from when scheduling started":                                                 "every note",
	// triggered
	"only when triggered": "triggered",
	// never runs
	"never runs": "never runs",
	// literal
	"minute 0, hour 0, day of month *, month H/3,2, day of week *":                                                                                                     "literal",
	"minute 0, hour 0, day of month 1, month *, day of week H/2":                                                                                                       "literal",
	"minute 0, hour 0, day of month 1,15,H, month *, day of week *":                                                                                                    "literal",
	"minute 0, hour 0, day of month 1,H/10, month *, day of week *":                                                                                                    "literal",
	"minute 0, hour 0, day of month H(31-1), month *, day of week *":                                                                                                   "literal",
	"minute 0, hour 0, day of month H(31-1)/2, month *, day of week *":                                                                                                 "literal",
	"minute 0, hour 0, day of month H, month *, day of week 0-6":                                                                                                       "literal",
	"minute 0, hour 0, day of month H,H(1-15), month *, day of week *":                                                                                                 "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1":                                                                                                      "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1, Berlin time, 1 hour ahead of UTC, 2 hours from March to October":                                     "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1, Berlin time, 1 hour ahead of UTC, 2 hours from March to October, and 6 hours ahead of New York time": "literal",
	"minute 0, hour 0, day of month L,H, month *, day of week *":                                                                                                       "literal",
	"minute 0, hour H(20-5), day of month *, month *, day of week *":                                                                                                   "literal",
	"minute 0, hour H(9-17)/2, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute 0, hour H/6,9, day of month *, month *, day of week *":                                                                                                     "literal",
	"minute 0,H, hour 9, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute 30, hour 9,H, day of month *, month *, day of week *":                                                                                                      "literal",
	"minute 30, hour H(20-23),H(1-5), day of month *, month *, day of week *":                                                                                          "literal",
	"minute 30, hour H(20-23),H(1-5), day of month *, month *, day of week *, UTC":                                                                                     "literal",
	"minute 5,H, hour *, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute H(0-29)/10, hour 9, day of month *, month *, day of week *":                                                                                                "literal",
	"minute H(59-0), hour *, day of month *, month *, day of week *":                                                                                                   "literal",
	"minute H(59-0), hour H/6, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute H,5, hour H, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute H/15,H/20, hour *, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute H/15,H/20, hour *, day of month *, month *, day of week *, Berlin time, 1 hour ahead of UTC, 2 hours from March to October":                                "literal",
	"second 5, minute H, hour *, day of month *, month *, day of week *":                                                                                               "literal",
	"second H, minute 30, hour H, day of month *, month *, day of week *":                                                                                              "literal",
	"second H, minute 5-10, hour 9-17, day of month *, month *, day of week *":                                                                                         "literal",
	"second H, minute H/15, hour *, day of month *, month *, day of week *":                                                                                            "literal",
	"second H,5, minute 0, hour *, day of month *, month *, day of week *":                                                                                             "literal",
	"second H/15, minute *, hour */2, day of month *, month *, day of week *":                                                                                          "literal",
	// zone
}

// sameRuns reports whether a and b run at the same times: the next 20 runs
// from the start of 2027 and from a leap day, zero times included.
func sameRuns(t *testing.T, a, b cron.Schedule) bool {
	t.Helper()
	return sameRunsFrom(t, a, b, []time.Time{
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2028, 2, 27, 0, 0, 0, 0, time.UTC),
	})
}

// sameRunsFrom reports whether a and b run at the same times: the next 20 runs
// from each of starts, zero times included.
func sameRunsFrom(t *testing.T, a, b cron.Schedule, starts []time.Time) bool {
	t.Helper()
	for _, from := range starts {
		x, y := from, from
		for range 20 {
			x, y = a.Next(x), b.Next(y)
			if !x.Equal(y) {
				return false
			}
		}
	}
	return true
}

// errOtherRuns is readsBack's error for a description that reads as a
// schedule with other runs.
var errOtherRuns = errors.New("reads back with other runs")

// readsBack returns nil if the golden's description reads as its spec does,
// or else the error that reading it gave, or errOtherRuns.
func readsBack(t *testing.T, g cron.DescribeGolden) error {
	t.Helper()
	p := g.Parser.WithHashKey("describe")
	want, err := p.Parse(g.Spec)
	if err != nil {
		t.Fatalf("parse %q: %v", g.Spec, err)
	}
	got, err := human.New(p).Parse("@lang-en " + g.Want)
	if err != nil {
		return err
	}
	// The next 20 runs of a dense schedule are all in its first minutes.
	wantBits, isSpec := timeBits(want)
	gotBits, ok := timeBits(got)
	if ok != isSpec || gotBits != wantBits || !sameRuns(t, want, got) {
		return errOtherRuns
	}
	return nil
}

func TestDescribeRoundTrip(t *testing.T) {
	for _, g := range cron.DescribeGoldenCases() {
		cron.SetDescribeYearForTest(t, g.Year)
		err := readsBack(t, g)
		reason, exempt := roundTripExempt[g.Want]
		switch {
		case errors.Is(err, errOtherRuns):
			t.Errorf("%q (%s) reads back to other runs, a wrong reading", g.Want, g.Spec)
		case exempt && err == nil:
			t.Errorf("%q reads back; remove it from roundTripExempt (%s)", g.Want, reason)
		case !exempt && err != nil:
			t.Errorf("%q (%s) does not read back as its spec: %v", g.Want, g.Spec, err)
		}
	}
}

// randomTimeItem returns one item of a field over 0 thru hi: a value, a
// range, a wrapped range or a step.
func randomTimeItem(r *rand.Rand, hi int) string {
	a, b := r.IntN(hi+1), r.IntN(hi+1)
	lo, top := min(a, b), max(a, b)
	switch k := r.IntN(6); {
	case k < 2:
		return strconv.Itoa(a)
	case k == 2:
		return fmt.Sprintf("%d-%d", lo, top)
	case k == 3:
		return fmt.Sprintf("%d-%d", top, lo)
	case k == 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(hi/2))
	case top-lo < 2: // too short for a step
		return strconv.Itoa(a)
	default:
		return fmt.Sprintf("%d-%d/%d", lo, top, 2+r.IntN(min(6, top-lo-1)))
	}
}

// randomTimeField returns a field over 0 thru hi: *, one item, or a list of
// two or three items.
func randomTimeField(r *rand.Rand, hi int) string {
	n := r.IntN(4)
	if n == 0 {
		return "*"
	}
	if n == 1 {
		return randomTimeItem(r, hi)
	}
	items := make([]string, n)
	for i := range items {
		items[i] = randomTimeItem(r, hi)
	}
	return strings.Join(items, ",")
}

// timeBits is the second, minute and hour fields of a schedule as one value
// to compare, without the bit that marks a field written as *.
func timeBits(s cron.Schedule) ([3]uint64, bool) {
	spec, ok := s.(*cron.SpecSchedule)
	if !ok {
		return [3]uint64{}, false
	}
	const sixty, day = 1<<60 - 1, 1<<24 - 1
	return [3]uint64{spec.Second & sixty, spec.Minute & sixty, spec.Hour & day}, true
}

// readsBackTimes reports whether the description of spec, which p parses,
// reads back as a schedule with the same seconds, minutes and hours, or
// errSkipped for a description no reader takes.
func readsBackTimes(t *testing.T, p cron.Parser, spec string) (string, error) {
	t.Helper()
	want, err := p.Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	if desc == "never runs" || strings.HasPrefix(desc, "second ") {
		return desc, errSkipped
	}
	got, err := human.New(p).Parse("@lang-en " + desc)
	if err != nil {
		return desc, err
	}
	gotBits, ok := timeBits(got)
	wantBits, _ := timeBits(want)
	if !ok || gotBits != wantBits || !sameRuns(t, want, got) {
		return desc, errOtherRuns
	}
	return desc, nil
}

var errSkipped = errors.New("never runs or given field by field")

// TestDescribeRoundTripTimes reads back the descriptions of random specs over
// the second, minute and hour fields, with every day.
func TestDescribeRoundTripTimes(t *testing.T) {
	const n, seed = 2000, 299
	p := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	r := rand.New(rand.NewPCG(seed, seed)) // fixed seed: the same specs on every run
	skipped := 0
	for range n {
		spec := randomTimeField(r, 59) + " " + randomTimeField(r, 59) + " " + randomTimeField(r, 23) + " * * *"
		desc, err := readsBackTimes(t, p, spec)
		switch {
		case errors.Is(err, errSkipped):
			skipped++
		case err != nil:
			t.Errorf("%q (%s) does not read back as its spec: %v", desc, spec, err)
		}
	}
	t.Logf("%d of %d random specs skipped (%.1f%%)", skipped, n, 100*float64(skipped)/n)
	if skipped*20 > n {
		t.Errorf("%d of %d random specs skipped, want at most 5%%", skipped, n)
	}
}

// randomDays returns a field of days over lo thru hi: *, or a list of one to
// three items from item.
func randomDays(r *rand.Rand, item func(*rand.Rand) string) string {
	n := r.IntN(4)
	if n == 0 {
		return "*"
	}
	items := make([]string, n)
	for i := range items {
		items[i] = item(r)
	}
	return strings.Join(items, ",")
}

// randomDomItem returns one item of the day of the month.
func randomDomItem(r *rand.Rand) string {
	a, b := 1+r.IntN(31), 1+r.IntN(31)
	switch r.IntN(9) {
	case 0, 1:
		return strconv.Itoa(a)
	case 2:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	case 3:
		return fmt.Sprintf("%d-%d", max(a, b), min(a, b))
	case 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(14))
	case 5:
		return "L"
	case 6:
		return "LW"
	case 7:
		return fmt.Sprintf("L-%d", 1+r.IntN(30))
	default:
		return strconv.Itoa(a) + "W"
	}
}

// randomDowItem returns one item of the day of the week.
func randomDowItem(r *rand.Rand) string {
	a, b := r.IntN(7), r.IntN(7)
	switch r.IntN(8) {
	case 0, 1:
		return strconv.Itoa(a)
	case 2:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	case 3:
		return fmt.Sprintf("%d-%d", max(a, b), min(a, b))
	case 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(6)) // */7 is Sunday alone
	case 5:
		return fmt.Sprintf("%d#%d", a, 1+r.IntN(5))
	default:
		return strconv.Itoa(a) + "#L"
	}
}

// randomMonth returns a month field: *, a value, a range or a step.
func randomMonth(r *rand.Rand) string {
	a, b := 1+r.IntN(12), 1+r.IntN(12)
	switch r.IntN(5) {
	case 0, 1:
		return "*"
	case 2:
		return strconv.Itoa(a)
	case 3:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	default:
		return fmt.Sprintf("*/%d", 2+r.IntN(5))
	}
}

// randomYear returns a year field: *, a year, a range or a step of more
// than six years.
func randomYear(r *rand.Rand) string {
	a, b := 2027+r.IntN(60), 2027+r.IntN(60)
	switch r.IntN(5) {
	case 0, 1:
		return "*"
	case 2:
		return strconv.Itoa(a)
	case 3:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	default:
		return fmt.Sprintf("%d-2200/%d", min(a, b), 7+r.IntN(10))
	}
}

// randomDaySpec returns a spec with seven fields.
func randomDaySpec(r *rand.Rand) string {
	times := []string{"0 0 0", "* * *", "0 * *", "0 30 9", "0 */7 *", "5 0 9-17", "0 0 */2", "0 */15 0-5"}
	return strings.Join([]string{
		times[r.IntN(len(times))],
		randomDays(r, randomDomItem), randomMonth(r), randomDays(r, randomDowItem), randomYear(r),
	}, " ")
}

// TestDescribeRoundTripDays reads back the descriptions of random specs of
// days, months and years, for a parser that joins the day fields by both, by
// either, and by either unless a field starts with a star step.
func TestDescribeRoundTripDays(t *testing.T) {
	const n = 2000
	base := cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Year | cron.Extended
	for name, opts := range map[string]cron.ParseOption{
		"both":   base,
		"either": base | cron.DowOrDom,
		"star":   base | cron.DowOrDom | cron.StepWildcard,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := cron.NewParser(opts)
			r := rand.New(rand.NewPCG(299, 2)) // fixed seed: the same specs on every run
			skipped := 0
			for range n {
				spec := randomDaySpec(r)
				desc, err := readsBackDays(t, p, spec)
				switch {
				case errors.Is(err, errSkipped):
					skipped++
				case err != nil:
					t.Errorf("%q (%s) does not read back as its spec: %v", desc, spec, err)
				}
			}
			t.Logf("%d of %d random specs skipped (%.1f%%)", skipped, n, 100*float64(skipped)/n)
			if skipped*20 > n {
				t.Errorf("%d of %d random specs skipped, want at most 5%%", skipped, n)
			}
		})
	}
}

// readsBackDays reports whether the description of spec, which p parses,
// reads back as a schedule with the same runs, or errSkipped for a schedule
// that never runs. A spec with a year field, that is, one whose last field is
// not "*", has its runs compared from 1 January of each year from 2026 to 2202,
// so that the year before the first run and the year after the last are seen.
// A spec with any year has them compared from the two usual starts, as
// sameRuns does.
func readsBackDays(t *testing.T, p cron.Parser, spec string) (string, error) {
	t.Helper()
	want, err := p.Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	if desc == "never runs" {
		return desc, errSkipped
	}
	got, err := human.New(p).Parse("@lang-en " + desc)
	if err != nil {
		return desc, err
	}
	starts := yearStarts(spec)
	if !sameRunsFrom(t, want, got, starts) {
		return desc, errOtherRuns
	}
	return desc, nil
}

// yearStarts returns where to compare the runs of spec. For a spec whose last
// field, the year, is "*", those are the two starts of sameRuns: the start of
// 2027 and a leap day. For a spec with a year field, they are 1 January of each
// year from 2026 to 2202.
func yearStarts(spec string) []time.Time {
	if strings.HasSuffix(spec, " *") {
		return []time.Time{
			time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2028, 2, 27, 0, 0, 0, 0, time.UTC),
		}
	}
	var starts []time.Time
	for y := 2026; y <= 2202; y++ {
		starts = append(starts, time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	return starts
}
