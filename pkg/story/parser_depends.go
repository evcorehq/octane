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

// isSubIndent returns true when tok is an indent token whose literal
// is longer than the standard four-space top-level indent.
func isSubIndent(tok lex.Token) bool {
	return tok.Kind == lex.TokenIndent && len(tok.Literal) > indentSize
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
// On the first malformed entry this function returns
// *diag.MalformedDependsError. So does a value on the line of the key, entry.
func (p *parser) parseDepends(entry metaEntry) ([]ast.Dependency, error) {
	if entry.value != "" {
		return nil, p.malformedEntry(entry, "a value on the line of the key")
	}

	var (
		deps []ast.Dependency
		cur  *dependsEntry
	)

	for isSubIndent(p.lex.Peek()) {
		_ = p.lex.Next() // consume the sub-indent token

		if p.lex.Peek().Kind != lex.TokenMetaKey {
			break
		}

		// The lexer always gives the key, the colon and the value together.
		keyTok, _, valTok := p.lex.Next(), p.lex.Next(), p.lex.Next()

		key, isBullet := strings.CutPrefix(strings.TrimSpace(keyTok.Literal), "-")
		if isBullet {
			var err error

			deps, err = p.appendEntry(deps, cur)
			if err != nil {
				return nil, err
			}

			cur = &dependsEntry{
				dep: ast.Dependency{
					Scope:    ast.ScopePerStation,
					Position: ast.Position{Line: keyTok.Line, Column: keyTok.Column},
				},
				seen: map[string]bool{},
			}
		}

		if cur == nil {
			return nil, p.malformedEntry(
				metaEntry{line: keyTok.Line, column: keyTok.Column}, "no '-' before the first field",
			)
		}

		if err := p.applySubKey(cur, strings.TrimSpace(key), valTok, len(deps)); err != nil {
			return nil, err
		}
	}

	return p.appendEntry(deps, cur)
}

// malformedEntry returns the error for a line that starts no dependency.
func (p *parser) malformedEntry(entry metaEntry, reason string) error {
	return &diag.MalformedDependsError{
		File:       p.file,
		Line:       entry.line,
		Column:     entry.column,
		Reason:     reason,
		Suggestion: "write '      - id: <story-id>' on the line below 'Depends:'",
	}
}

// dependsEntry is the Depends bullet that is being parsed.
type dependsEntry struct {
	dep ast.Dependency
	// seen holds the fields that the entry has already.
	seen map[string]bool
}

// appendEntry appends the dependency of a completed entry to deps. It does
// nothing when no entry has started.
func (p *parser) appendEntry(deps []ast.Dependency, entry *dependsEntry) ([]ast.Dependency, error) {
	if entry == nil {
		return deps, nil
	}

	if entry.dep.ID == "" {
		return nil, &diag.MalformedDependsError{
			File:       p.file,
			Line:       entry.dep.Position.Line,
			Column:     entry.dep.Position.Column,
			EntryIndex: len(deps),
			Reason:     "missing id field",
			Suggestion: "add '  - id: <story-id>' to the Depends block",
		}
	}

	return append(deps, entry.dep), nil
}

// applySubKey sets the id or the scope of the entry at entryIndex. Unknown
// sub-keys are tolerated for forward compatibility.
func (p *parser) applySubKey(entry *dependsEntry, subKey string, valTok lex.Token, entryIndex int) error {
	val := strings.TrimSpace(valTok.Literal)

	malformed := func(reason, suggestion string) error {
		return &diag.MalformedDependsError{
			File:       p.file,
			Line:       valTok.Line,
			Column:     valTok.Column,
			EntryIndex: entryIndex,
			Reason:     reason,
			Suggestion: suggestion,
		}
	}

	if entry.seen[subKey] {
		return malformed("the field "+subKey+" twice", "start each dependency with '-'")
	}

	entry.seen[subKey] = true

	switch subKey {
	case "id":
		entry.dep.ID = val
	case "scope":
		scope, err := parseScope(val)
		if err != nil {
			return malformed(err.Error(), "scope must be per-station, per-run, or global")
		}

		entry.dep.Scope = scope
	default:
	}

	return nil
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
