// SPDX-License-Identifier: MIT

package story

import (
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
	"github.com/evcorehq/octane/pkg/story/lex"
)

// errExpectedColonAfterScenario is the error of a Scenario without a title.
var errExpectedColonAfterScenario = errors.New("expected ':' after Scenario")

// indentSize is the number of spaces of one level of indentation.
const indentSize = 4

// parseOptionalSteps parses the section of kind, such as Background, and
// returns its steps. It returns nil when the section is not next.
func (p *parser) parseOptionalSteps(kind lex.TokenKind) ([]ast.Step, error) {
	if p.lex.Peek().Kind != kind {
		return nil, nil
	}

	_ = p.lex.Next() // consume the section keyword

	return p.requireSteps(kind, p.parseSteps())
}

// requireSteps returns steps, which the section of kind has. A section of kind without
// steps is an error: it would pass without a check.
func (p *parser) requireSteps(kind lex.TokenKind, steps []ast.Step) ([]ast.Step, error) {
	if len(steps) > 0 {
		return steps, nil
	}

	return nil, p.unexpected("a step in "+kind.String(), "indent each step with four spaces")
}

// unexpected returns the error for the next token, which is not what the
// grammar expects.
func (p *parser) unexpected(expected, suggestion string) error {
	tok := p.lex.Peek()

	return &diag.UnexpectedTokenError{
		File:       p.file,
		Line:       tok.Line,
		Column:     tok.Column,
		Got:        tok.Kind.String(),
		Expected:   expected,
		Suggestion: suggestion,
	}
}

// parseScenario parses the Scenario section that is next, of the form
// "Scenario: <title>\n<steps>". Parallel blocks embedded within the scenario
// body are flattened: their steps are collected into the scenario's step list
// and the Parallel/End-Parallel markers are discarded.
func (p *parser) parseScenario() (ast.Scenario, error) {
	scTok := p.lex.Next()

	colonTok := p.lex.Next()
	if colonTok.Kind != lex.TokenColon {
		return ast.Scenario{}, fmt.Errorf(
			fmtPosExpected,
			p.file, colonTok.Line, colonTok.Column,
			errExpectedColonAfterScenario, colonTok.Kind,
		)
	}

	titleTok := p.lex.Next()

	steps, err := p.parseScenarioBody()
	if err != nil {
		return ast.Scenario{}, err
	}

	return ast.Scenario{
		Name:  titleTok.Literal,
		Steps: steps,
		Position: ast.Position{
			Line:   scTok.Line,
			Column: scTok.Column,
		},
	}, nil
}

// parseScenarioBody collects all steps in a Scenario, including steps inside
// Parallel blocks (which are flattened into the step list). The loop exits
// when neither an indented step nor a Parallel keyword is the next token.
func (p *parser) parseScenarioBody() ([]ast.Step, error) {
	var steps []ast.Step

	for {
		switch p.lex.Peek().Kind { //nolint:exhaustive // the other kinds end the body
		case lex.TokenIndent:
			steps = append(steps, p.parseSteps()...)
		case lex.TokenParallel:
			_ = p.lex.Next()

			block, err := p.parseParallelBlock()
			if err != nil {
				return nil, err
			}

			steps = append(steps, block...)
		default:
			return p.requireSteps(lex.TokenScenario, steps)
		}
	}
}

// parseParallelBlock collects steps between a Parallel and End-Parallel
// keyword pair. Parallel blocks are currently flattened into the containing
// step list (reserved for future concurrent execution semantics). It consumes
// the End-Parallel token.
func (p *parser) parseParallelBlock() ([]ast.Step, error) {
	steps, err := p.requireSteps(lex.TokenParallel, p.parseSteps())
	if err != nil {
		return nil, err
	}

	if p.lex.Peek().Kind != lex.TokenEndParallel {
		return nil, p.unexpected(
			"End-Parallel", "indent each step of the block, and end the block with 'End-Parallel'",
		)
	}

	_ = p.lex.Next()

	return steps, nil
}

// parseSteps collects step lines while the next token is an indent. A line with
// no step keyword is a step of kind ast.StepAction, such as the teardown action
// "Disconnect station X", or continues the step above it.
func (p *parser) parseSteps() []ast.Step {
	var steps []ast.Step

	for p.lex.Peek().Kind == lex.TokenIndent {
		_ = p.lex.Next() // consume the indent

		step := p.parseStep()
		if last := len(steps) - 1; last >= 0 && isContinuation(step, steps[last]) {
			steps[last].Text += " " + step.Text

			continue
		}

		steps = append(steps, step)
	}

	for index := range steps {
		steps[index].Text, steps[index].Requirements = splitRequirements(steps[index].Text)
	}

	return steps
}

// isContinuation reports whether step continues the text of prev. A long
// step may wrap onto the next lines: a line with no step keyword that is
// indented deeper than the keyword of the step above it is part of that
// step. A bare action at the same indent as the steps, such as
// "Disconnect station "CP01"" in Teardown, is a step of its own.
func isContinuation(step, prev ast.Step) bool {
	return step.Kind == ast.StepAction &&
		step.Position.Column > prev.Position.Column
}

// parseStep reads the step after an indent. The lexer gives a step keyword and
// its text there, or the whole line.
func (p *parser) parseStep() ast.Step {
	tok := p.lex.Next()
	step := ast.Step{Kind: ast.StepAction, Position: ast.Position{Line: tok.Line, Column: tok.Column}}

	switch tok.Kind { //nolint:exhaustive // the lexer gives no other kind here
	case lex.TokenGiven:
		step.Kind = ast.StepGiven
	case lex.TokenWhen:
		step.Kind = ast.StepWhen
	case lex.TokenThen:
		step.Kind = ast.StepThen
	case lex.TokenAnd:
		step.Kind = ast.StepAnd
	case lex.TokenBut:
		step.Kind = ast.StepBut
	default:
		step.Text = strings.TrimSpace(tok.Literal)

		return step
	}

	step.Text = p.lex.Next().Literal

	return step
}
