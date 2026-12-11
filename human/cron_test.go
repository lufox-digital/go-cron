// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestIssuePhrases verifies the phrases that #299 asks for.
func TestIssuePhrases(t *testing.T) {
	t.Parallel()
	tests := []specTest{
		{"every 5 minutes", "*/5 * * * *"},
		{"every hour", "0 * * * *"},
		{"daily at 9am", "0 9 * * *"},
		{"daily at 9:30am", "30 9 * * *"},
		{"weekdays at 6pm", "0 18 * * 1-5"},
		{"every monday at noon", "0 12 * * 1"},
		{"first day of month at midnight", "0 0 1 * *"},
		{"0 9 * * MON-FRI", "0 9 * * MON-FRI"},
		{"every 30 minutes", "*/30 * * * *"},
		{"every 6 hours", "0 */6 * * *"},
		{"every 3 days", "@every_start 72h"},
		{"every 2 weeks", "@every_start 336h"},
		{"every minute", "* * * * *"},
		{"every day", "0 0 * * *"},
		{"at 14:30", "30 14 * * *"},
		{"at 2:30pm", "30 14 * * *"},
		{"at noon", "0 12 * * *"},
		{"at midnight", "0 0 * * *"},
		{"daily", "0 0 * * *"},
		{"weekdays", "0 0 * * 1-5"},
		{"weekends", "0 0 * * 0,6"},
		{"every monday", "0 0 * * 1"},
		{"every tuesday", "0 0 * * 2"},
		{"every sunday", "0 0 * * 0"},
		{"on monday, wednesday, friday", "0 0 * * 1,3,5"},
		{"weekdays at 9am", "0 9 * * 1-5"},
		{"every monday at 3pm", "0 15 * * 1"},
		{"first day of month", "0 0 1 * *"},
		{"last day of month", "0 0 L * *"},
	}
	checkSpecs(t, cron.FullParser(), tests)

	c := cron.New(cron.WithParser(human.New(cron.FullParser())))
	for _, tt := range tests {
		if _, err := c.AddFunc(tt.text, func() {}); err != nil {
			t.Errorf("AddFunc(%q): %v", tt.text, err)
		}
		if err := c.ValidateSpec(tt.text); err != nil {
			t.Errorf("ValidateSpec(%q): %v", tt.text, err)
		}
	}
}

// TestParserOptions verifies that parse options don't change what a text means.
func TestParserOptions(t *testing.T) {
	t.Parallel()
	tests := []specTest{
		{"every 2 days", "@every_start 48h"},
		{"weekdays at 9 am", "0 9 * * 1-5"},
		{"every 5 minutes", "*/5 * * * *"},
	}
	for _, options := range []cron.ParseOption{cron.AlignEvery, cron.RobfigCompat} {
		checkSpecs(t, cron.MustNewParser(standardFields|cron.Descriptor|options), tests)
	}
}

// TestOptionReplacesParser verifies what the documentation says about options
// that set the parser.
func TestOptionReplacesParser(t *testing.T) {
	t.Parallel()
	c := cron.New(cron.WithParser(human.New(cron.StandardParser())), cron.WithSeconds())
	if _, err := c.AddFunc("daily", func() {}); err == nil {
		t.Error("WithSeconds kept the English parser")
	}
}
