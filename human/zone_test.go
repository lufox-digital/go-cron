// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func TestZones(t *testing.T) {
	t.Parallel()
	const newYork = "CRON_TZ=America/New_York 0 9 * * *"
	checkSpecs(t, cron.FullParser(), []specTest{
		{"at 9 am every day New York time", newYork},
		{"New York time, at 9 am", newYork},
		{"at 9 am every day in New York time", newYork},
		{"daily at 9 am new york time", newYork},
		{"DAILY AT 9 AM NEW YORK TIME", newYork},
		{"at 9 am every day in America/New_York", newYork},
		{"at 9 am every day in america/new_york", newYork},
		{"at 9 am every day in AMERICA/NEW_york", newYork},
		{"at 9 am every day in us/eastern", "CRON_TZ=US/Eastern 0 9 * * *"},
		{"at 9 am every day in etc/gmt+5", "CRON_TZ=Etc/GMT+5 0 9 * * *"},
		{"at 9 am every day in antarctica/mcmurdo", "CRON_TZ=Antarctica/McMurdo 0 9 * * *"},
		{"at 9 am every day mcmurdo time", "CRON_TZ=Antarctica/McMurdo 0 9 * * *"},
		{"at 9 am GMT", "CRON_TZ=GMT 0 9 * * *"},
		{"daily in gmt", "CRON_TZ=GMT 0 0 * * *"},
		{"daily New York time, 5 hours behind GMT", "CRON_TZ=America/New_York 0 0 * * *"},
		{"CRON_TZ=America/New_York daily at 9 am", newYork},
		{"TZ=America/New_York daily at 9 am", newYork},
		{`TZ="America/New_York" daily at 9 am`, newYork},
		{"at 9 am UTC", "CRON_TZ=UTC 0 9 * * *"},
		{"at 9 am UTC time", "CRON_TZ=UTC 0 9 * * *"},
		{"at 9 am in UTC", "CRON_TZ=UTC 0 9 * * *"},
		{"in January in UTC", "CRON_TZ=UTC 0 0 * 1 *"},
		{"daily US/Eastern time", "CRON_TZ=US/Eastern 0 0 * * *"},
		{"daily Knox time", "CRON_TZ=America/Indiana/Knox 0 0 * * *"},
		{"daily Port-au-Prince time", "CRON_TZ=America/Port-au-Prince 0 0 * * *"},
		{"daily Dar es Salaam time", "CRON_TZ=Africa/Dar_es_Salaam 0 0 * * *"},
		{"daily Port of Spain time", "CRON_TZ=America/Port_of_Spain 0 0 * * *"},
		{"daily McMurdo time", "CRON_TZ=Antarctica/McMurdo 0 0 * * *"},
		{"every 5 minutes on Monday Tokyo time", "CRON_TZ=Asia/Tokyo */5 * * * 1"},
		{"every 2 days Tokyo time", "CRON_TZ=Asia/Tokyo @every_start 48h"},
		// the shift that a description has
		{"at 9 am every day New York time, 5 hours behind UTC, 4 hours from March to November", newYork},
		{"at 9 am every day New York time, 5 hours behind UTC, and 3 hours ahead of Los Angeles time", newYork},
		{"at 9 am New York time, 5 hours behind UTC on Monday", "CRON_TZ=America/New_York 0 9 * * 1"},
	})
}

func TestZoneErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"daily in America/New_Yrok", cron.ErrTimeZoneUnknown, "America/New_Yrok"},
		{"daily Nowhere time", cron.ErrTimeZoneUnknown, "Nowhere"},
		{"daily EST time", cron.ErrTimeZoneUnknown, "EST"},
		{"TZ=Nowhere daily", cron.ErrTimeZoneUnknown, "Nowhere"},
		{"TZ= daily", cron.ErrTimeZoneUnknown, "TZ="},
		{"daily in ../etc/passwd", cron.ErrTimeZoneUnknown, "../etc/passwd"},
		{"daily in AMERICA/Argentina", cron.ErrTimeZoneUnknown, "AMERICA/Argentina"},
		{"daily in america/argentina", cron.ErrTimeZoneUnknown, "america/argentina"},
		{"daily UTC, 5 hours behind AMERICA/Argentina time", cron.ErrTimeZoneUnknown, "AMERICA/Argentina"},
		{"daily GMT, 5 hours behind Nowhere time", cron.ErrTimeZoneUnknown, "Nowhere"},
		{"daily EST", human.ErrUnknownWord, "EST"},
		{"daily in EST", human.ErrUnknownWord, "EST"},
		{"daily time", human.ErrMisplacedWord, "time"},
		{"in UTC", human.ErrMissingWord, "UTC"},
		{"New York time", human.ErrMissingWord, "time"},
		{"evry day New York time", human.ErrUnknownWord, "evry"},
		{"TZ=UTC daily New York time", human.ErrMisplacedWord, "New York time"},
		{"daily UTC New York time", human.ErrMisplacedWord, "New York time"},
		{"at 9 am UTC, 5 hours behind", human.ErrMisplacedWord, "5"},
		{"at 9 am UTC 5 hours ahead", human.ErrMisplacedWord, "5"},
		{"at 9 am UTC, 5 hours from March to November", human.ErrMisplacedWord, "5"},
		{"daily New York time, 5 hours", human.ErrMisplacedWord, "5"},
		{"daily New York time, 5 days behind UTC", human.ErrMisplacedWord, "5"},
		{"daily, 5 hours behind UTC", human.ErrMisplacedWord, "5"},
	})
}

// TestZoneOfDescription verifies that the description of a spec with a zone
// reads as that spec.
func TestZoneOfDescription(t *testing.T) {
	t.Parallel()
	losAngeles, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	h := human.New(cron.FullParser())
	for _, spec := range []string{
		"CRON_TZ=UTC 0 9 * * *",
		"CRON_TZ=America/New_York 0 9 * * *",
		"CRON_TZ=Asia/Kolkata 30 9 * * 1-5",
		"CRON_TZ=Europe/London 0 9 * * 1,3,5",
		"CRON_TZ=Australia/Lord_Howe 0 9 1 * *",
		"CRON_TZ=Pacific/Chatham 0 9 L * *",
		"CRON_TZ=America/Indiana/Knox 0 9 * 1,6 *",
		"CRON_TZ=US/Eastern 0 9 * * 5#3",
		"CRON_TZ=Etc/GMT+5 0 9 * * *",
		"CRON_TZ=Africa/Casablanca 15 * * * *",
		"CRON_TZ=America/Los_Angeles 0 9 * * *",
	} {
		for _, opts := range [][]cron.DescribeOption{nil, {cron.WithSchedulerLocation(losAngeles)}, {cron.WithSchedulerLocation(time.Local)}} {
			text, err := cron.FullParser().DescribeSpec(spec, opts...)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := h.Spec(en(text)); err != nil || got != spec {
				t.Errorf("%s\n reads as %q, %v\nwant %q", text, got, err, spec)
			}
		}
	}
}
