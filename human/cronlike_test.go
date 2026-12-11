// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import "testing"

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
