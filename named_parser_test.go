// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"errors"
	"slices"
	"strings"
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

// TestNamedParserEmbedsParser verifies that Parser has no ParseNamed, so a type
// that embeds it is not a NamedParser by promotion.
func TestNamedParserEmbedsParser(t *testing.T) {
	t.Parallel()
	for _, p := range []any{Parser{}, &Parser{}} {
		if _, ok := p.(NamedParser); ok {
			t.Errorf("%T is a NamedParser", p)
		}
	}
}

// keyErrorParser is a NamedParser whose Parse reports a missing key in its own
// ParseError, as a parser from another package would.
type keyErrorParser struct{ Parser }

func (p keyErrorParser) Parse(spec string) (Schedule, error) {
	if _, err := p.Parser.Parse(spec); err != nil {
		return nil, &ParseErrors{{Spec: spec, Kind: ErrHashKeyRequired, Err: errors.New("needs a key")}}
	}
	return p.Parser.Parse(spec)
}

func (p keyErrorParser) ParseNamed(spec, name string) (Schedule, error) {
	return p.ParseWithHashKey(spec, name)
}

// TestNamedParserValidateSpec verifies that ValidateSpec retries a spec that
// needs a key through ParseNamed, with a stand-in name, also when the parser
// reports the missing key in its own error.
func TestNamedParserValidateSpec(t *testing.T) {
	t.Parallel()
	var names []string
	c := New(WithParser(namesParser{hashParser(), &names}))
	if err := c.ValidateSpec("H * * * *"); err != nil {
		t.Errorf("NamedParser without a key: %v", err)
	}
	if want := []string{"", "validate"}; !slices.Equal(names, want) {
		t.Errorf("parsed with names %q, want %q", names, want)
	}
	c = New(WithParser(keyErrorParser{hashParser()}))
	if err := c.ValidateSpec("H * * * *"); err != nil {
		t.Errorf("NamedParser with its own key error: %v", err)
	}
}

// spreadParser is a HashKeyNeeder: it reads "spread" as H, so a spec can need
// the key without a word that starts with H.
type spreadParser struct{ namesParser }

func (p spreadParser) Parse(spec string) (Schedule, error) {
	return p.namesParser.Parse(strings.ReplaceAll(spec, "spread", "H"))
}

func (p spreadParser) ParseNamed(spec, name string) (Schedule, error) {
	return p.namesParser.ParseNamed(strings.ReplaceAll(spec, "spread", "H"), name)
}

func (p spreadParser) NeedsHashKey(spec string) bool { return strings.Contains(spec, "spread") }

var _ HashKeyNeeder = spreadParser{}

// TestHashKeyNeeder verifies that a Cron gives the name of a job to a parser
// that asks for it, and only for the specs that need it, and that the options
// of a job run once when it is not needed.
func TestHashKeyNeeder(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		spec, name, want string
		options          int
	}{
		{spec: "spread * * * *", name: "job-a", want: "job-a", options: 2},
		{spec: "spread * * * *", options: 2},
		{spec: "H * * * *", name: "job-a", want: "job-a", options: 2}, // NeedsHashKey is false for it
		{spec: "0 * * * *", name: "job-a", options: 1},
		{spec: "0 * * * *", options: 1},
	} {
		var names []string
		ran := 0
		c := New(WithParser(spreadParser{namesParser{hashParser().WithHashKey("key"), &names}}))
		if _, err := c.AddFunc(tt.spec, func() {}, WithName(tt.name), func(*Entry) { ran++ }); err != nil {
			t.Fatal(err)
		}
		if want := []string{tt.want}; !slices.Equal(names, want) {
			t.Errorf("%q, name %q: parsed with names %q, want %q", tt.spec, tt.name, names, want)
		}
		if ran != tt.options {
			t.Errorf("%q, name %q: options ran %d times, want %d", tt.spec, tt.name, ran, tt.options)
		}
	}
}

// TestHashKeyNeederValidateSpec verifies that ValidateSpec accepts a spec that
// needs a key without an H expression, as a named job can run it.
func TestHashKeyNeederValidateSpec(t *testing.T) {
	t.Parallel()
	var names []string
	c := New(WithParser(spreadParser{namesParser{hashParser(), &names}}))
	if err := c.ValidateSpec("spread * * * *"); err != nil {
		t.Error(err)
	}
	if want := []string{"", "validate"}; !slices.Equal(names, want) {
		t.Errorf("parsed with names %q, want %q", names, want)
	}
}

// hourlyOnly wraps a HashKeyNeeder and changes only Parse.
type hourlyOnly struct{ spreadParser }

var errNotHourly = errors.New("not hourly")

func (p hourlyOnly) Parse(spec string) (Schedule, error) {
	if !strings.HasSuffix(spec, " * * * *") {
		return nil, errNotHourly
	}
	return p.spreadParser.Parse(spec)
}

// TestHashKeyNeederWrapper verifies that a wrapper which changes only Parse is
// not bypassed for a named job whose spec needs no key.
func TestHashKeyNeederWrapper(t *testing.T) {
	t.Parallel()
	var names []string
	c := New(WithParser(hourlyOnly{spreadParser{namesParser{hashParser(), &names}}}))
	if _, err := c.AddFunc("0 9 * * *", func() {}, WithName("job-a")); !errors.Is(err, errNotHourly) {
		t.Errorf("got %v, want %v", err, errNotHourly)
	}
}

// TestNamedParserUpdates verifies that the methods that add or update a named
// entry give its name to a NamedParser, for an H expression and for a spec
// that a HashKeyNeeder needs the key for.
func TestNamedParserUpdates(t *testing.T) {
	t.Parallel()
	for _, spec := range []string{"H 9 * * *", "spread 9 * * *"} {
		var names []string
		c := New(WithParser(spreadParser{namesParser{hashParser(), &names}}))
		id, err := c.UpsertJob(spec, FuncJob(func() {}), WithName("job-a"))
		if err != nil {
			t.Fatal(err)
		}
		w := NewWorkflow("wf")
		w.StepFunc("job-c", spec, func() {})
		for _, err := range []error{
			c.UpdateJobByName("job-a", spec),
			c.UpdateJob(id, spec),
			c.UpdateEntryJob(id, spec, FuncJob(func() {})),
			c.UpdateEntryJobByName("job-a", spec, FuncJob(func() {})),
			errOf(c.DrainAndUpsertJob(spec, FuncJob(func() {}), WithName("job-a"))),
			errOf(c.AddOnceFunc(spec, func() {}, WithName("job-b"))),
			c.AddWorkflow(w),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		want := []string{"job-a", "job-a", "job-a", "job-a", "job-a", "job-a", "job-b", "job-c", "job-c"}
		if !slices.Equal(names, want) {
			t.Errorf("%q: parsed with names %q, want %q", spec, names, want)
		}
	}
}

// errOf returns the error of a call that returns a value and an error.
func errOf[T any](_ T, err error) error { return err }
