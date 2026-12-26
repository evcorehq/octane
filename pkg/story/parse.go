// SPDX-License-Identifier: MIT

// Package story parses .story DSL files into an abstract syntax tree.
// It is the public entry point for the OCTANE story parser.
//
// The grammar is defined in ADR 0006:
//
//	story = meta_section background? setup? scenario+ teardown?
//
// Parse is the only exported function; all other symbols in this package
// are unexported helpers used by the section sub-parsers.
package story

import (
	"bytes"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
	"github.com/evcorehq/octane/pkg/story/lex"
)

// parser holds the per-file lexer and the source path used in diagnostics.
type parser struct {
	file string
	lex  *lex.Tokenizer
}

// Parse parses a single .story file from its byte content.
// file is the filesystem path, used only in error messages.
// Returns (*ast.Story, nil) on success or (nil, error) on failure.
// The text of the error starts with the file, the line and the column. The error
// has a type of pkg/story/diag when the grammar is right and the content is not.
func Parse(file string, src []byte) (*ast.Story, error) {
	if err := rejectTabs(file, src); err != nil {
		return nil, err
	}

	p := &parser{
		file: file,
		lex:  lex.NewLexer(file, src),
	}

	return p.parseStory()
}

// rejectTabs returns an error for the first tab in src. A tab would look like
// the spaces of the grammar, and mean something else.
func rejectTabs(file string, src []byte) error {
	before, _, found := bytes.Cut(src, []byte("\t"))
	if !found {
		return nil
	}

	return &diag.UnexpectedTokenError{
		File:       file,
		Line:       1 + bytes.Count(before, []byte("\n")),
		Column:     len(before) - bytes.LastIndexByte(before, '\n'),
		Got:        "tab",
		Expected:   "spaces",
		Suggestion: "write four spaces for each level of indentation",
	}
}

// parseStory is the root production. It drives the top-level grammar:
//
//	story = meta_section background? setup? scenario+ teardown?
//
// After all sections are collected it calls validateParameters to check
// that every {placeholder} in step text is declared in Meta.Parameters.
func (p *parser) parseStory() (*ast.Story, error) {
	startTok := p.lex.Peek()

	meta, err := p.parseMeta()
	if err != nil {
		return nil, err
	}

	sections, err := p.parseStorySections()
	if err != nil {
		return nil, err
	}

	groups := sections.stepGroups()

	err = validateParameters(p.file, meta.Parameters, groups)
	if err != nil {
		return nil, err
	}

	err = validateRequirements(p.file, meta.Tags, groups)
	if err != nil {
		return nil, err
	}

	return &ast.Story{
		Path:       p.file,
		Meta:       meta,
		Background: sections.background,
		Setup:      sections.setup,
		Scenarios:  sections.scenarios,
		Teardown:   sections.teardown,
		Position: ast.Position{
			Line:   startTok.Line,
			Column: startTok.Column,
		},
	}, nil
}

// storySections groups the four optional/required grammar sections.
type storySections struct {
	background []ast.Step
	setup      []ast.Step
	scenarios  []ast.Scenario
	teardown   []ast.Step
}

// stepGroups returns the steps of each section, in the order of the grammar.
func (s storySections) stepGroups() [][]ast.Step {
	groups := [][]ast.Step{s.background, s.setup}

	for _, scenario := range s.scenarios {
		groups = append(groups, scenario.Steps)
	}

	return append(groups, s.teardown)
}

// parseStorySections parses Background?, Setup?, Scenario+, Teardown? and
// validates that at least one Scenario is present.
func (p *parser) parseStorySections() (storySections, error) {
	var (
		sections storySections
		err      error
	)

	sections.background, err = p.parseOptionalSteps(lex.TokenBackground)
	if err != nil {
		return storySections{}, err
	}

	sections.setup, err = p.parseOptionalSteps(lex.TokenSetup)
	if err != nil {
		return storySections{}, err
	}

	sections.scenarios, err = p.parseAllScenarios()
	if err != nil {
		return storySections{}, err
	}

	sections.teardown, err = p.parseOptionalSteps(lex.TokenTeardown)
	if err != nil {
		return storySections{}, err
	}

	return sections, p.expectEOF()
}

// expectEOF returns an error when the next token is not EOF.
func (p *parser) expectEOF() error {
	if p.lex.Peek().Kind == lex.TokenEOF {
		return nil
	}

	return p.unexpected("EOF", "remove or relocate content after the final section (Background, Scenario, Teardown)")
}

// parseAllScenarios parses one or more Scenario blocks. It returns
// *diag.MissingSectionError when the file ends before one, and
// *diag.UnexpectedTokenError when something else is in its place.
func (p *parser) parseAllScenarios() ([]ast.Scenario, error) {
	var scenarios []ast.Scenario

	for p.lex.Peek().Kind == lex.TokenScenario {
		sc, err := p.parseScenario()
		if err != nil {
			return nil, err
		}

		scenarios = append(scenarios, sc)
	}

	if len(scenarios) == 0 {
		tok := p.lex.Peek()
		if tok.Kind != lex.TokenEOF {
			return nil, p.unexpected(
				"Scenario",
				"the sections are Meta, Background, Setup, Scenario and Teardown, in this order",
			)
		}

		return nil, &diag.MissingSectionError{
			File:       p.file,
			Line:       tok.Line,
			Column:     tok.Column,
			Section:    "Scenario",
			Suggestion: "add at least one 'Scenario: <title>' block",
		}
	}

	return scenarios, nil
}
