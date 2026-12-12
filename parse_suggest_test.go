// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package cron

import (
	"errors"
	"strings"
	"testing"
)

func TestParseErrorSuggestion(t *testing.T) {
	long := NewParser(stdFields).WithMinEveryInterval(1 << 40) // about 18 minutes
	roundUp := NewParser(stdFields | EveryRoundUp).WithMinEveryInterval(1 << 40)
	tests := []struct {
		p          Parser
		spec, want string
	}{
		// Descriptors.
		{NewParser(stdFields), "@dayly", "@daily"},
		{NewParser(stdFields), "@Daily", "@daily"},
		{NewParser(stdFields), "@dialy", "@daily"},
		{NewParser(stdFields), "@monthy", "@monthly"},
		{NewParser(stdFields), "@anually", "@annually"},
		{NewParser(stdFields), "TZ=UTC @houry", "@hourly"},
		{NewParser(stdFields), "@evry 5m", "@every 5m"},
		{NewParser(stdFields), "@Every 5 minutes", "@every 5m"},
		{NewParser(stdFields), "@every-start 5m", "@every_start 5m"},
		{NewParser(stdFields), "@noon", ""},
		{NewParser(stdFields), "@reboot", ""},
		{NewParser(stdFields), "@", ""},
		{NewParser(stdFields), "@every", ""},
		{NewParser(stdFields), "@evry x", ""},
		{NewParser(stdFields), "@daily 5m", ""},

		// Durations.
		{NewParser(stdFields), "@every 5 minutes", "5m"},
		{NewParser(stdFields), "@every  5m", "5m"},
		{NewParser(stdFields), "@every 1h 30m", "1h30m"},
		{NewParser(stdFields), "@every 1 hour, 30 mins", "1h30m"},
		{NewParser(stdFields), "@every 2 days", "48h"},
		{NewParser(stdFields), "@every 1w", "168h"},
		{NewParser(stdFields), "@every 1.5 hours", "1h30m"},
		{NewParser(stdFields), "@every 2.3 hours", "2h18m"},
		{NewParser(stdFields), "@every 4.1 seconds", "4.1s"},
		{NewParser(stdFields), "@every 90 Seconds", "1m30s"},
		{NewParser(stdFields), "@every minute", "1m"},
		{NewParser(stdFields), "@every_aligned 5 min", "5m"},
		{NewParser(stdFields), "@every 5", ""},
		{NewParser(stdFields), "@every 5 months", ""},
		{NewParser(stdFields), "@every 1h30", ""},
		{NewParser(stdFields), "@every 1.2.3 hours", ""},
		{NewParser(stdFields), "@every -5 minutes", ""},
		{NewParser(stdFields), "@every 0 minutes", ""},
		{NewParser(stdFields), "@every 99999999999999999999 days", ""},
		{NewParser(stdFields), "@every ", ""},
		{long, "@every 5 minutes", ""},
		{long, "@evry 5m", ""},
		{roundUp, "@every 5 minutes", "5m"},
		{roundUp, "@evry 5m", "@every 5m"},
		// The spec with the suggestion would be one byte too long.
		{NewParser(stdFields), "@evry " + strings.Repeat("0", MaxSpecLength-8) + "1s", ""},
		{NewParser(stdFields), "@evry " + strings.Repeat("0", MaxSpecLength-9) + "1s", "@every " + strings.Repeat("0", MaxSpecLength-9) + "1s"},
		// The same for a duration: 1w becomes 168h, two bytes longer, so the
		// spec with it would be 1025 bytes, then 1024.
		{NewParser(stdFields), "TZ=UTC" + strings.Repeat(" ", MaxSpecLength-16) + "@every 1w", ""},
		{NewParser(stdFields), "TZ=UTC" + strings.Repeat(" ", MaxSpecLength-17) + "@every 1w", "168h"},

		// Names.
		{NewParser(stdFields), "0 0 * * MONDAY", "MON"},
		{NewParser(stdFields), "0 0 * * thurs", "THU"},
		{NewParser(stdFields), "0 0 1 September *", "SEP"},
		{NewParser(stdFields), "0 0 1 sept *", "SEP"},
		{NewParser(stdFields), "0 0 * * x-FRIDAY", ""},
		{NewParser(extOption), "0 0 * * friday#3", "FRI"},
		{NewParser(stdFields), "0 0 1 MONDAY *", ""},
		{NewParser(stdFields), "0 0 * * MO", ""},
		{NewParser(stdFields), "0 0 * * MONDAYS", ""},
		{NewParser(stdFields), "0 0 MONDAY * *", ""},
	}
	for _, tt := range tests {
		if got := parseErrors(t, tt.p, tt.spec)[0].Suggestion; got != tt.want {
			t.Errorf("%q: suggestion %q, want %q", tt.spec, got, tt.want)
		}
	}

	errs := parseErrors(t, NewParser(stdFields), "0 0 * * MONDAY-FRIDAY")
	if len(errs) != 2 || errs[1].Suggestion != "FRI" {
		t.Errorf("a range of names: %v", errs)
	}
}

func TestParseErrorSuggestionText(t *testing.T) {
	tests := []struct{ spec, want string }{
		{"@dayly", `"@dayly": unknown descriptor "@dayly", did you mean "@daily"?`},
		{"@every 5 minutes", `"@every 5 minutes": "5 minutes" is not a duration such as 1h30m, did you mean "5m"?`},
		{"0 0 * * MONDAY", `"0 0 * * MONDAY": day of the week: "MONDAY" is not a number or a name, did you mean "MON"?`},
		{"0 0 * * MONDAY-FRIDAY", `"0 0 * * MONDAY-FRIDAY": day of the week: "MONDAY" is not a number or a name, did you mean "MON"? (and 1 more)`},
	}
	for _, tt := range tests {
		if _, err := ParseStandard(tt.spec); err == nil || err.Error() != tt.want {
			t.Errorf("got  %v\nwant %s", err, tt.want)
		}
	}
	var errs *ParseErrors
	if _, err := ParseStandard("@dayly"); !errors.As(err, &errs) {
		t.Fatalf("@dayly: %v is not a *ParseErrors", err)
	}
	if got := errs.Detail(); got != "@dayly\n"+`|- unknown descriptor "@dayly", did you mean "@daily"?` {
		t.Errorf("Detail() = %s", got)
	}
}
