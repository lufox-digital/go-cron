// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"strings"
	"testing"

	cron "github.com/netresearch/go-cron"
)

// TestZoneCase verifies the case of a zone's name, which matters only on some
// systems.
func TestZoneCase(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"new_york":            "New_York",
		"NEW_YORK":            "New_York",
		"new_York":            "New_York",
		"America/New_York":    "America/New_York",
		"america/new_york":    "America/New_York",
		"AMERICA/NEW_YORK":    "America/New_York",
		"dar_es_salaam":       "Dar_es_Salaam",
		"Port_of_Spain":       "Port_of_Spain",
		"PORT_OF_SPAIN":       "Port_of_Spain",
		"port-au-prince":      "Port-au-Prince",
		"porto-novo":          "Porto-Novo",
		"McMurdo":             "McMurdo",
		"US/Eastern":          "US/Eastern",
		"Etc/GMT+5":           "Etc/GMT+5",
		"Canada/newfoundland": "Canada/Newfoundland",
	} {
		if got := capitalize(name); got != want {
			t.Errorf("capitalize(%q) = %q, want %q", name, got, want)
		}
	}
}

// TestZoneSpelling verifies that a zone's name takes the spelling of the zone
// files, whatever case it is written in. It needs the zone files.
func TestZoneSpelling(t *testing.T) {
	t.Parallel()
	if zoneFile("America/New_York") == "" {
		t.Skip("no zone files in " + zoneDir)
	}
	h := New(cron.FullParser())
	for text, want := range map[string]string{
		"at 9 am every day in us/eastern":         "CRON_TZ=US/Eastern 0 9 * * *",
		"at 9 am every day in etc/gmt+5":          "CRON_TZ=Etc/GMT+5 0 9 * * *",
		"at 9 am every day in antarctica/mcmurdo": "CRON_TZ=Antarctica/McMurdo 0 9 * * *",
		"at 9 am every day mcmurdo time":          "CRON_TZ=Antarctica/McMurdo 0 9 * * *",
		"CRON_TZ=us/eastern at 9 am every day":    "CRON_TZ=US/Eastern 0 9 * * *",
		"TZ=america/new_york at 9 am every day":   "CRON_TZ=America/New_York 0 9 * * *",
		"at 9 am every day in AMERICA/NEW_york":   "CRON_TZ=America/New_York 0 9 * * *",
	} {
		zone := strings.TrimPrefix(strings.Fields(want)[0], "CRON_TZ=")
		if zoneFile(zone) == "" {
			t.Logf("%s: no zone file; some systems install legacy names such as US/Eastern separately", zone)
			continue
		}
		if got, err := h.Spec("@lang-en " + text); err != nil || got != want {
			t.Errorf("Spec(%q) = %q, %v, want %q", text, got, err, want)
		}
	}
}

// TestZoneWithoutFiles verifies that a zone with ordinary capitals is found in
// any case where the zone files are missing. It isn't parallel, as it hides them
// from the whole package.
func TestZoneWithoutFiles(t *testing.T) {
	if caseBlind() {
		t.Skip("the system finds a zone in any case")
	}
	read, ok := zoneLists.Load(zoneDir)
	zoneLists.Store(zoneDir, []string{})
	t.Cleanup(func() {
		zoneLists.Delete(zoneDir)
		if ok {
			zoneLists.Store(zoneDir, read)
		}
	})
	h := New(cron.FullParser())
	for text, want := range map[string]string{
		"daily in america/new_york":     "CRON_TZ=America/New_York 0 0 * * *",
		"TZ=america/new_york daily":     "CRON_TZ=America/New_York 0 0 * * *",
		"CRON_TZ=europe/berlin daily":   "CRON_TZ=Europe/Berlin 0 0 * * *",
		"TZ='AMERICA/NEW_YORK' daily":   "CRON_TZ=America/New_York 0 0 * * *",
		"TZ=Antarctica/McMurdo daily":   "CRON_TZ=Antarctica/McMurdo 0 0 * * *",
		"CRON_TZ=Etc/GMT+5 at 9 am":     "CRON_TZ=Etc/GMT+5 0 9 * * *",
		"TZ=antarctica/mcmurdo daily":   "", // unusual capitals
		"TZ=america/new_yrok every day": "",
	} {
		got, err := h.Spec("@lang-en " + text)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("Spec(%q) = %q, %v, want %q", text, got, err, want)
		}
	}
}
