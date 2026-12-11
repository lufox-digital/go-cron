// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"slices"
	"testing"
)

// namesParser is a NamedParser that records the name each spec came with.
type namesParser struct {
	Parser
	names *[]string
}

func (p namesParser) Parse(spec string) (Schedule, error) {
	*p.names = append(*p.names, "")
	return p.Parser.Parse(spec)
}

func (p namesParser) ParseNamed(spec, name string) (Schedule, error) {
	*p.names = append(*p.names, name)
	return p.ParseWithHashKey(spec, name)
}

// TestNamedParser verifies that a custom parser gets the name of a job whose
// spec has an H expression.
func TestNamedParser(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		spec, name, want string
	}{
		{spec: "H * * * *", name: "job-a", want: "job-a"},
		{spec: "H * * * *"},
		{spec: "0 * * * *", name: "job-a"},
	} {
		var names []string
		c := New(WithParser(namesParser{hashParser().WithHashKey("key"), &names}))
		if _, err := c.AddFunc(tt.spec, func() {}, WithName(tt.name)); err != nil {
			t.Fatal(err)
		}
		if want := []string{tt.want}; !slices.Equal(names, want) {
			t.Errorf("%q, name %q: parsed with names %q, want %q", tt.spec, tt.name, names, want)
		}
	}
}

// TestNamedParserEmbedsParser verifies that embedding Parser doesn't make a
// type a NamedParser.
func TestNamedParserEmbedsParser(t *testing.T) {
	t.Parallel()
	if _, ok := any(tokyoParser{}).(NamedParser); ok {
		t.Error("a type that embeds Parser is a NamedParser")
	}
}
