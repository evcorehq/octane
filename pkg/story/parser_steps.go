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
	errExpectedBackground         = errors.New("expected Background keyword")
	errExpectedSetup              = errors.New("expected Setup keyword")
	errExpectedTeardown           = errors.New("expected Teardown keyword")
	errExpectedScenario           = errors.New("expected Scenario keyword")
	errExpectedColonAfterScenario = errors.New("expected ':' after Scenario")
	errExpectedScenarioTitle      = errors.New(
		"expected scenario title text after 'Scenario:'",
	)
	errExpectedStepText    = errors.New("expected step text after keyword")
	errExpectedStepKeyword = errors.New(
		"expected step keyword (Given/When/Then/And/But)",
	)
)

// stepKindZero is the zero value returned alongside an error by
// stepKindFromToken when the token cannot be mapped to any step kind.
// Required by the add-constant linter rule.
const stepKindZero ast.StepKind = 0

// indentedColumn is the minimum column value that indicates a token
// was preceded by at least one space of indentation.
const indentedColumn = 1

// indentSize is the minimum number of leading spaces for an indented step.
const indentSize = 4

// parseBackground implements T-001-24: expects TokenBackground followed by
// one or more indented step lines. Returns the collected steps.
func (p *parser) parseBackground() ([]ast.Step, error) {
	tok := p.lex.Next()
	if tok.Kind != lex.TokenBackground {
		return nil, fmt.Errorf(
			fmtPosExpected,
			p.file, tok.Line, tok.Column,
			errExpectedBackground, tok.Kind,
		)
	}

	return p.parseSteps()
}

// parseSetup implements T-001-24: expects TokenSetup followed by one or
// more indented step lines. Returns the collected steps.
func (p *parser) parseSetup() ([]ast.Step, error) {
	tok := p.lex.Next()
	if tok.Kind != lex.TokenSetup {
		return nil, fmt.Errorf(
			fmtPosExpected,
			p.file, tok.Line, tok.Column,
			errExpectedSetup, tok.Kind,
		)
	}

	return p.parseSteps()
}

// parseTeardown implements T-001-24: expects TokenTeardown followed by one
// or more indented step lines. Returns the collected steps.
func (p *parser) parseTeardown() ([]ast.Step, error) {
	tok := p.lex.Next()
	if tok.Kind != lex.TokenTeardown {
		return nil, fmt.Errorf(
			fmtPosExpected,
			p.file, tok.Line, tok.Column,
			errExpectedTeardown, tok.Kind,
		)
	}

	return p.parseSteps()
}

// parseScenario implements T-001-24: parses a single Scenario section of the
// form "Scenario: <title>\n<steps>". Parallel blocks embedded within the
// scenario body are flattened: their steps are collected into the scenario's
// step list and the Parallel/End-Parallel markers are discarded.
func (p *parser) parseScenario() (ast.Scenario, error) {
	scTok := p.lex.Next()
	if scTok.Kind != lex.TokenScenario {
		return ast.Scenario{}, fmt.Errorf(
			fmtPosExpected,
			p.file, scTok.Line, scTok.Column,
			errExpectedScenario, scTok.Kind,
		)
	}

	colonTok := p.lex.Next()
	if colonTok.Kind != lex.TokenColon {
		return ast.Scenario{}, fmt.Errorf(
			fmtPosExpected,
			p.file, colonTok.Line, colonTok.Column,
			errExpectedColonAfterScenario, colonTok.Kind,
		)
	}

	titleTok := p.lex.Next()
	if titleTok.Kind != lex.TokenText {
		return ast.Scenario{}, fmt.Errorf(
			fmtPosExpected,
			p.file, titleTok.Line, titleTok.Column,
			errExpectedScenarioTitle, titleTok.Kind,
		)
	}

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
		batch, done, err := p.parseScenarioBodyStep()
		if err != nil {
			return nil, err
		}

		if done {
			return steps, nil
		}

		steps = append(steps, batch...)
	}
}

// parseScenarioBodyStep processes one token from a scenario body. It returns
// (steps, done=true, nil) when no more scenario-body tokens remain.
func (p *parser) parseScenarioBodyStep() ([]ast.Step, bool, error) {
	peek := p.lex.Peek()

	if isIndentToken(peek) {
		batch, err := p.parseSteps()

		return batch, false, err
	}

	if peek.Kind == lex.TokenParallel {
		_ = p.lex.Next() // consume Parallel

		inner, err := p.parseParallelBlock()

		return inner, false, err
	}

	return nil, true, nil
}

// parseParallelBlock collects steps between a Parallel and End-Parallel
// keyword pair. Parallel blocks are currently flattened into the containing
// step list (reserved for future concurrent execution semantics). The
// End-Parallel token is consumed before returning.
func (p *parser) parseParallelBlock() ([]ast.Step, error) {
	var steps []ast.Step

	for {
		batch, done, err := p.parseParallelBlockStep()
		if err != nil {
			return nil, err
		}

		if done {
			return steps, nil
		}

		steps = append(steps, batch...)
	}
}

// parseParallelBlockStep processes one token inside a Parallel block.
// It returns (nil, done=true, nil) when End-Parallel or EOF is encountered.
func (p *parser) parseParallelBlockStep() ([]ast.Step, bool, error) {
	peek := p.lex.Peek()

	isTerminator := peek.Kind == lex.TokenEndParallel ||
		peek.Kind == lex.TokenEOF

	if isTerminator {
		if peek.Kind == lex.TokenEndParallel {
			_ = p.lex.Next() // consume End-Parallel
		}

		return nil, true, nil
	}

	if isIndentToken(peek) {
		batch, err := p.parseSteps()

		return batch, false, err
	}

	// Skip unrecognised tokens inside a Parallel block rather than
	// erroring, so that future Parallel sub-syntax does not break
	// existing parsers.
	_ = p.lex.Next()

	return nil, false, nil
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
	return tok.Kind == lex.TokenIllegal && tok.Column > indentedColumn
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

		if step == nil {
			continue
		}

		if last := len(steps) - 1; last >= 0 && isContinuation(*step, steps[last]) {
			steps[last].Text += " " + step.Text

			continue
		}

		steps = append(steps, *step)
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
// It returns (step, done=true, nil) when no step token is available.
// The step pointer is nil when the token produced no AST node (never
// happens in practice, but kept for type safety).
func (p *parser) parseOneStep() (*ast.Step, bool, error) {
	peek := p.lex.Peek()

	if isBareStepToken(peek) {
		tok := p.lex.Next()
		step := ast.Step{
			Kind: ast.StepAction,
			Text: strings.TrimSpace(tok.Literal),
			Position: ast.Position{
				Line:   tok.Line,
				Column: tok.Column,
			},
		}

		return &step, false, nil
	}

	if !isIndentToken(peek) {
		return nil, true, nil
	}

	return p.parseIndentedStep()
}

// parseIndentedStep consumes a TokenIndent, reads the following keyword
// token, and returns the assembled ast.Step. For bare text lines (where
// the keyword token is TokenIllegal) it returns an action step directly.
func (p *parser) parseIndentedStep() (*ast.Step, bool, error) {
	_ = p.lex.Next() // consume the indent

	kwTok := p.lex.Next()

	kind, bare, err := stepKindFromToken(kwTok)
	if err != nil {
		return nil, false, fmt.Errorf(
			"%s:%d:%d: %w",
			p.file, kwTok.Line, kwTok.Column, err,
		)
	}

	if bare {
		step := ast.Step{
			Kind: ast.StepAction,
			Text: strings.TrimSpace(kwTok.Literal),
			Position: ast.Position{
				Line:   kwTok.Line,
				Column: kwTok.Column,
			},
		}

		return &step, false, nil
	}

	textTok := p.lex.Next()
	if textTok.Kind != lex.TokenText {
		return nil, false, fmt.Errorf(
			"%s:%d:%d: %w after %s, got %s",
			p.file, textTok.Line, textTok.Column,
			errExpectedStepText, kwTok.Literal, textTok.Kind,
		)
	}

	step := ast.Step{
		Kind: kind,
		Text: textTok.Literal,
		Position: ast.Position{
			Line:   kwTok.Line,
			Column: kwTok.Column,
		},
	}

	return &step, false, nil
}

// stepKindFromToken maps a lexer token to the AST StepKind constant. The
// second return value is true when the token represents a bare text line
// (TokenIllegal used as StepAction) rather than a Gherkin keyword.
// An error is returned only for token kinds that cannot be interpreted as
// any step at all.
func stepKindFromToken(tok lex.Token) (ast.StepKind, bool, error) {
	switch tok.Kind {
	case lex.TokenGiven:
		return ast.StepGiven, false, nil
	case lex.TokenWhen:
		return ast.StepWhen, false, nil
	case lex.TokenThen:
		return ast.StepThen, false, nil
	case lex.TokenAnd:
		return ast.StepAnd, false, nil
	case lex.TokenBut:
		return ast.StepBut, false, nil
	case lex.TokenIllegal:
		// A bare indented line with no step keyword and no colon
		// (so the lexer emitted TokenIllegal). Treat as StepAction.
		return ast.StepAction, true, nil

	case lex.TokenEOF,
		lex.TokenNewline,
		lex.TokenComment,
		lex.TokenIndent,
		lex.TokenMeta,
		lex.TokenBackground,
		lex.TokenSetup,
		lex.TokenScenario,
		lex.TokenTeardown,
		lex.TokenParallel,
		lex.TokenEndParallel,
		lex.TokenMetaKey,
		lex.TokenColon,
		lex.TokenValue,
		lex.TokenText:
		return stepKindZero, false, fmt.Errorf(
			"%w, got %s", errExpectedStepKeyword, tok.Kind,
		)
	}

	// Unreachable: all TokenKind values handled above.
	return stepKindZero, false, fmt.Errorf(
		"%w, got %s", errExpectedStepKeyword, tok.Kind,
	)
}
