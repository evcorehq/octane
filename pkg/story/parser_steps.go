// SPDX-License-Identifier: MIT

package story

import (
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/lex"
)

// Sentinel errors for parser_steps parse failures.
var (
	errExpectedColonAfterScenario = errors.New("expected ':' after Scenario")
	errExpectedStepKeyword        = errors.New(
		"expected step keyword (Given/When/Then/And/But)",
	)
)

// indentSize is the minimum number of leading spaces for an indented step.
const indentSize = 4

// parseOptionalSteps parses the section of kind, such as Background, and
// returns its steps. It returns nil when the section is not next.
func (p *parser) parseOptionalSteps(kind lex.TokenKind) ([]ast.Step, error) {
	if p.lex.Peek().Kind != kind {
		return nil, nil
	}

	_ = p.lex.Next() // consume the section keyword

	return p.parseSteps()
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
		parse := p.parseSteps

		if tok := p.lex.Peek(); tok.Kind == lex.TokenParallel {
			_ = p.lex.Next()
			parse = p.parseParallelBlock
		} else if !isIndentToken(tok) {
			return steps, nil
		}

		batch, err := parse()
		if err != nil {
			return nil, err
		}

		steps = append(steps, batch...)
	}
}

// parseParallelBlock collects steps between a Parallel and End-Parallel
// keyword pair. Parallel blocks are currently flattened into the containing
// step list (reserved for future concurrent execution semantics). It consumes
// the End-Parallel token, and stops at the end of the file too.
func (p *parser) parseParallelBlock() ([]ast.Step, error) {
	var steps []ast.Step

	for {
		tok := p.lex.Peek()

		if isIndentToken(tok) {
			batch, err := p.parseSteps()
			if err != nil {
				return nil, err
			}

			steps = append(steps, batch...)

			continue
		}

		// Skip any other token rather than erroring, so that future Parallel
		// sub-syntax does not break existing parsers.
		_ = p.lex.Next()

		if tok.Kind == lex.TokenEndParallel || tok.Kind == lex.TokenEOF {
			return steps, nil
		}
	}
}

// isIndentToken reports whether tok is a TokenIndent with at least one level
// of indentation (four or more leading spaces).
func isIndentToken(tok lex.Token) bool {
	return tok.Kind == lex.TokenIndent && len(tok.Literal) >= indentSize
}

// isBareStepToken reports whether tok is a TokenIllegal produced by the
// lexer's no-colon path in scanMetaEntry. In that path the lexer consumes
// the leading spaces into the key literal's position, so the token arrives
// at column >= 2 without a preceding TokenIndent. Any TokenIllegal whose
// column is > 1 (i.e. it was indented) is treated as a bare action step.
func isBareStepToken(tok lex.Token) bool {
	return tok.Kind == lex.TokenIllegal && tok.Column > 1
}

// parseSteps collects step lines while the next token is an indent of at
// least four spaces, or a bare TokenIllegal produced from an indented line
// with no step keyword and no colon. Each step line produces an ast.Step.
// Bare text lines are stored with kind ast.StepAction, supporting teardown
// actions like "Disconnect station X".
func (p *parser) parseSteps() ([]ast.Step, error) {
	var steps []ast.Step

	for {
		step, done, err := p.parseOneStep()
		if err != nil {
			return nil, err
		}

		if done {
			for index := range steps {
				steps[index].Text, steps[index].Requirements = splitRequirements(steps[index].Text)
			}

			return steps, nil
		}

		if last := len(steps) - 1; last >= 0 && isContinuation(step, steps[last]) {
			steps[last].Text += " " + step.Text

			continue
		}

		steps = append(steps, step)
	}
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

// parseOneStep reads the next step from the token stream.
// It returns done=true when no step token is available.
func (p *parser) parseOneStep() (ast.Step, bool, error) {
	peek := p.lex.Peek()

	if isBareStepToken(peek) {
		return bareStep(p.lex.Next()), false, nil
	}

	if !isIndentToken(peek) {
		return ast.Step{}, true, nil
	}

	_ = p.lex.Next() // consume the indent

	kwTok := p.lex.Next()
	if kwTok.Kind == lex.TokenIllegal {
		// A bare indented line with no step keyword and no colon.
		return bareStep(kwTok), false, nil
	}

	kind, err := stepKindFromToken(kwTok)
	if err != nil {
		return ast.Step{}, false, fmt.Errorf(
			"%s:%d:%d: %w",
			p.file, kwTok.Line, kwTok.Column, err,
		)
	}

	return ast.Step{
		Kind:     kind,
		Text:     p.lex.Next().Literal, // the lexer always gives the text after the keyword
		Position: ast.Position{Line: kwTok.Line, Column: kwTok.Column},
	}, false, nil
}

// bareStep returns the action step of a line that has no step keyword.
func bareStep(tok lex.Token) ast.Step {
	return ast.Step{
		Kind:     ast.StepAction,
		Text:     strings.TrimSpace(tok.Literal),
		Position: ast.Position{Line: tok.Line, Column: tok.Column},
	}
}

// stepKindFromToken returns the kind of step that a keyword token starts. It
// returns an error for a token that is not a step keyword.
func stepKindFromToken(tok lex.Token) (ast.StepKind, error) {
	switch tok.Kind { //nolint:exhaustive // the other kinds are errors
	case lex.TokenGiven:
		return ast.StepGiven, nil
	case lex.TokenWhen:
		return ast.StepWhen, nil
	case lex.TokenThen:
		return ast.StepThen, nil
	case lex.TokenAnd:
		return ast.StepAnd, nil
	case lex.TokenBut:
		return ast.StepBut, nil
	default:
		return 0, fmt.Errorf("%w, got %s", errExpectedStepKeyword, tok.Kind)
	}
}
