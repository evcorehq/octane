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

// errUnknownScope is the sentinel error returned by parseScope when the
// raw scope string is not one of the three recognised literals.
var errUnknownScope = errors.New("unknown scope value")

// subIndentMinLen is the length threshold distinguishing a Depends
// sub-indent from a top-level indent (4 spaces or one tab).
const subIndentMinLen = 4

// isSubIndent returns true when tok is an indent token whose literal
// is longer than the standard four-space top-level indent.
func isSubIndent(tok lex.Token) bool {
	return tok.Kind == lex.TokenIndent && len(tok.Literal) > subIndentMinLen
}

// dependsEntry is one bullet of a Depends block while it is being parsed.
type dependsEntry struct {
	dependency ast.Dependency
	index      int
	idSet      bool
}

// parseDepends parses the indented YAML-style Depends block that follows a
// "Depends:" meta key. The lexer has already consumed the "Depends:" key,
// colon, and (empty) value tokens. This function reads subsequent indented
// lines of the form:
//
//   - id:    <story-id>
//     scope: <per-station|per-run|global>
//
// Each bullet (lines whose MetaKey literal starts with "-") begins a new
// Dependency entry. The scope field defaults to ScopePerStation when absent.
// A line before the first bullet is ignored. On the first malformed entry this
// function returns *diag.MalformedDependsError.
func (p *parser) parseDepends() ([]ast.Dependency, error) {
	var (
		deps    []ast.Dependency
		current *dependsEntry
	)

	for isSubIndent(p.lex.Peek()) {
		_ = p.lex.Next() // consume the sub-indent

		keyTok := p.lex.Peek()
		if keyTok.Kind != lex.TokenMetaKey {
			break
		}

		_ = p.lex.Next() // consume the key
		_ = p.lex.Next() // the lexer gives a colon and a value after each key
		valTok := p.lex.Next()

		subKey, isBullet := strings.CutPrefix(strings.TrimSpace(keyTok.Literal), "-")

		if isBullet {
			var err error

			deps, err = p.appendEntry(deps, current)
			if err != nil {
				return nil, err
			}

			current = &dependsEntry{
				dependency: ast.Dependency{
					Scope:    ast.ScopePerStation,
					Position: ast.Position{Line: keyTok.Line, Column: keyTok.Column},
				},
				index: len(deps),
			}
		}

		if current == nil {
			continue
		}

		err := p.applySubKey(current, strings.TrimSpace(subKey), valTok)
		if err != nil {
			return nil, err
		}
	}

	return p.appendEntry(deps, current)
}

// applySubKey sets the id or scope field of entry.
func (p *parser) applySubKey(entry *dependsEntry, subKey string, valTok lex.Token) error {
	value := strings.TrimSpace(valTok.Literal)

	switch subKey {
	case "id":
		entry.dependency.ID = value
		entry.idSet = true

	case "scope":
		scope, err := parseScope(value)
		if err != nil {
			return &diag.MalformedDependsError{
				File:       p.file,
				Line:       valTok.Line,
				Column:     valTok.Column,
				EntryIndex: entry.index,
				Reason:     err.Error(),
				Suggestion: "scope must be per-station, per-run, or global",
			}
		}

		entry.dependency.Scope = scope

	default: // Unknown sub-key; tolerate for forward compatibility.
	}

	return nil
}

// appendEntry adds a complete entry to deps. A nil entry, when no bullet has
// started, adds nothing.
func (p *parser) appendEntry(deps []ast.Dependency, entry *dependsEntry) ([]ast.Dependency, error) {
	if entry == nil {
		return deps, nil
	}

	if !entry.idSet {
		return nil, &diag.MalformedDependsError{
			File:       p.file,
			Line:       entry.dependency.Position.Line,
			Column:     entry.dependency.Position.Column,
			EntryIndex: entry.index,
			Reason:     "missing id field",
			Suggestion: "add '  - id: <story-id>' to the Depends block",
		}
	}

	return append(deps, entry.dependency), nil
}

// parseScope converts a raw string to an ast.Scope value. It returns a
// non-nil error when the value is not one of the three recognised literals.
func parseScope(raw string) (ast.Scope, error) {
	switch raw {
	case "per-station":
		return ast.ScopePerStation, nil
	case "per-run":
		return ast.ScopePerRun, nil
	case "global":
		return ast.ScopeGlobal, nil
	default:
		return 0, fmt.Errorf("%w: %q", errUnknownScope, raw)
	}
}
