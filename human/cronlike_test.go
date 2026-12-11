// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import "testing"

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

func TestLooksLikeCron(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"":                          true,
		"mon fri":                   true,
		"60 * * * *":                true,
		"60 24 1 1 1":               true,
		"@dayly":                    true,
		"5":                         true,
		"* * *":                     true,
		"evry * day":                true,
		"1,,2 -5 3/ 4 5":            true,
		"0 0 LW,15W Jan FRI#3,mon":  true,
		"H(0-29)/5 H * * *":         true,
		"H(0-29)/5 H L-3 1 MON#L":   true,
		"TZ=UTC":                    true,
		"TZ=UTC 1 2 3":              true,
		"CRON_TZ=UTC @daily":        true,
		"mon and fri":               false,
		"Monday":                    false,
		"Hourly":                    false,
		"evry 5 minutes":            false,
		"TZ=UTC daily":              false,
		"CRON_TZ=UTC daily at 9 am": false,
		"9am":                       false,
	} {
		if got := looksLikeCron(text); got != want {
			t.Errorf("looksLikeCron(%q) = %v", text, got)
		}
	}
}
