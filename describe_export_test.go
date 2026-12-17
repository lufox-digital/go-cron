// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import "testing"

// DescribeGolden is one golden description with the parser that wrote it.
type DescribeGolden struct {
	Spec    string
	Want    string
	Parser  Parser
	Literal bool
	Year    int // the year the zone clause is for; 0 is 2027
}

// DescribeGoldenCases returns the goldens of TestDescribeSpec, each with its
// parser resolved as that test resolves it. It is for the tests of other
// packages and is in the test binary only.
func DescribeGoldenCases() []DescribeGolden {
	cases := make([]DescribeGolden, 0, len(describeGoldens))
	for _, tt := range describeGoldens {
		var p Parser
		if tt.parser != nil {
			p = *tt.parser
		} else {
			p, _ = tryParserForOptions(newDescribeConfig(tt.opts).parse)
		}
		cases = append(cases, DescribeGolden{
			Spec: tt.spec, Want: tt.want, Parser: p, Literal: tt.literal, Year: tt.year,
		})
	}
	return cases
}

// SetDescribeYearForTest makes year, or 2027 for 0, the year the zone clauses
// are computed for until the test ends.
func SetDescribeYearForTest(t *testing.T, year int) {
	t.Helper()
	pinDescribeYear(t)
	setDescribeYear(year)
}
