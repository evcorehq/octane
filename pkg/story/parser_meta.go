// SPDX-License-Identifier: MIT

package story

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
	"github.com/evcorehq/octane/pkg/story/lex"
)

// fmtPosExpected is the shared positional error format string used across
// parser_meta and parser_steps.
const fmtPosExpected = "%s:%d:%d: %w, got %s"

// Sentinel errors for parser_meta parse failures.
var (
	errExpectedMetaSection = errors.New(
		"expected Meta section at top of file",
	)
	errStationsNotInt = errors.New(
		"stations value is not a valid integer",
	)
	errStationsOutOfRange = errors.New(
		"stations value is out of range; must be between 1 and 10000",
	)
	errExpectedMetaKey     = errors.New("expected meta key")
	errRepeatedMetaKey     = errors.New("the Meta section has a key twice")
	errDurationNotPositive = errors.New("want a duration above zero")
)

// metaEntry is the internal representation of a single parsed meta line.
type metaEntry struct {
	key   string
	value string
	line  int
	// column is the one of the value.
	column int
}

// parseMeta parses the Meta section, and checks that the required keys are
// present and that the Spec-Ref and the helper tag agree.
func (p *parser) parseMeta() (ast.Meta, error) {
	tok := p.lex.Next()
	if tok.Kind != lex.TokenMeta {
		return ast.Meta{}, fmt.Errorf(
			fmtPosExpected,
			p.file, tok.Line, tok.Column, errExpectedMetaSection, tok.Kind,
		)
	}

	meta := ast.Meta{Position: ast.Position{Line: tok.Line, Column: tok.Column}}
	tracker := &metaTracker{keys: map[string]bool{}}

	if err := p.collectMetaEntries(&meta, tracker); err != nil {
		return ast.Meta{}, err
	}

	if err := validateMetaRequired(p.file, meta, tracker); err != nil {
		return ast.Meta{}, err
	}

	return meta, nil
}

// isTopLevelIndent reports whether the next token is a standard four-space
// top-level meta indent.
func isTopLevelIndent(tok lex.Token) bool {
	return tok.Kind == lex.TokenIndent && tok.Literal == "    "
}

// collectMetaEntries reads all indented meta-entry lines and applies them
// to meta using the provided tracker. It stops when the next token is no
// longer a top-level indent.
func (p *parser) collectMetaEntries(
	meta *ast.Meta,
	tracker *metaTracker,
) error {
	for isTopLevelIndent(p.lex.Peek()) {
		_ = p.lex.Next() // consume indent

		entry, err := p.parseMetaEntry()
		if err != nil {
			return err
		}

		if tracker.keys[entry.key] {
			return fmt.Errorf(
				"%s:%d:%d: %w: %q", p.file, entry.line, indentSize+1, errRepeatedMetaKey, entry.key,
			)
		}

		tracker.keys[entry.key] = true

		err = p.applyMetaEntry(meta, entry, tracker)
		if err != nil {
			return err
		}
	}

	return nil
}

// metaTracker records which keys have been seen, and where the Spec-Ref is.
type metaTracker struct {
	keys          map[string]bool
	specRefLine   int
	specRefColumn int
}

// applyMetaEntry populates the correct ast.Meta field based on entry.key.
// It mutates meta in place and records presence of required keys in tracker.
func (p *parser) applyMetaEntry(
	meta *ast.Meta,
	entry metaEntry,
	tracker *metaTracker,
) error {
	if strings.HasPrefix(entry.key, "-") {
		return p.malformedEntry(
			metaEntry{line: entry.line, column: indentSize + 1}, "the entry has the indent of a Meta key",
		)
	}

	switch entry.key {
	case "Stations":
		return p.applyMetaStations(meta, entry)

	case "Timeout":
		timeout, err := p.parsePositiveDuration(entry)
		meta.Timeout = timeout

		return err

	case "Cache-TTL":
		ttl, err := p.parsePositiveDuration(entry)
		meta.CacheTTL = &ttl

		return err

	case "Depends":
		return p.applyMetaDepends(meta, entry)

	default:
		applyMetaSimpleEntry(meta, entry, tracker)
	}

	return nil
}

// applyMetaSimpleEntry handles meta keys that never return an error:
// Name, Id, Spec-Ref, Tags, Parameters, and unknown keys (tolerated for
// forward compatibility).
func applyMetaSimpleEntry(
	meta *ast.Meta,
	entry metaEntry,
	tracker *metaTracker,
) {
	switch entry.key {
	case "Name":
		meta.Name = entry.value

	case "Id":
		meta.ID = entry.value

	case "Spec-Ref":
		if entry.value != "" {
			meta.SpecRef = &entry.value
		}

		tracker.specRefLine = entry.line
		tracker.specRefColumn = entry.column

	case "Tags":
		meta.Tags = append(meta.Tags, splitList(entry.value)...)

	case "Parameters":
		meta.Parameters = append(meta.Parameters, splitList(entry.value)...)

	default: // Unknown keys are silently tolerated for forward compatibility.
	}
}

// applyMetaStations parses and validates the Stations integer value.
func (p *parser) applyMetaStations(
	meta *ast.Meta,
	entry metaEntry,
) error {
	count, err := strconv.Atoi(entry.value)
	if err != nil {
		return fmt.Errorf(
			"%s:%d:%d: %w: %q",
			p.file, entry.line, entry.column,
			errStationsNotInt, entry.value,
		)
	}

	const minStations, maxStations = 1, 10000

	if count < minStations || count > maxStations {
		return fmt.Errorf(
			"%s:%d:%d: %w: got %d",
			p.file, entry.line, entry.column,
			errStationsOutOfRange, count,
		)
	}

	meta.Stations = count

	return nil
}

// parsePositiveDuration parses the value of entry, a duration above zero.
func (p *parser) parsePositiveDuration(entry metaEntry) (time.Duration, error) {
	duration, err := time.ParseDuration(entry.value)
	if err != nil {
		return 0, fmt.Errorf(
			"%s:%d:%d: %s value %q is not a valid duration: %w",
			p.file, entry.line, entry.column, entry.key, entry.value, err,
		)
	}

	if duration <= 0 {
		return 0, fmt.Errorf(
			"%s:%d:%d: %w: %s value %q",
			p.file,
			entry.line,
			entry.column,
			errDurationNotPositive,
			entry.key,
			entry.value,
		)
	}

	return duration, nil
}

// applyMetaDepends delegates to parseDepends and assigns the result.
func (p *parser) applyMetaDepends(meta *ast.Meta, entry metaEntry) error {
	deps, err := p.parseDepends(entry)
	if err != nil {
		return err
	}

	meta.Depends = deps

	return nil
}

// validateMetaRequired checks that all required Meta keys are present and
// that the Spec-Ref / helper-tag contract is satisfied. It returns a typed
// diag error on the first violation found.
func validateMetaRequired(
	file string,
	meta ast.Meta,
	tracker *metaTracker,
) error {
	required := []struct {
		present         bool
		key, suggestion string
	}{
		{meta.Name != "", "Name", "add 'Name: <test name>' to the Meta section"},
		{meta.ID != "", "Id", "add 'Id: <snake_case_id>' to the Meta section"},
		{meta.Stations > 0, "Stations", "add 'Stations: 1' to the Meta section"},
		{len(meta.Tags) > 0, "Tags", "add 'Tags: <comma-separated tags>' to the Meta section"},
	}

	for _, one := range required {
		if !one.present {
			return &diag.MissingKeyError{
				File:       file,
				Line:       meta.Position.Line,
				Column:     meta.Position.Column,
				Key:        one.key,
				Suggestion: one.suggestion,
			}
		}
	}

	return validateSpecRef(file, meta, tracker)
}

// validateSpecRef enforces the helper-tag vs Spec-Ref contract:
//   - helper stories must NOT have Spec-Ref
//   - conformance stories MUST have Spec-Ref
func validateSpecRef(file string, meta ast.Meta, tracker *metaTracker) error {
	isHelper := slices.Contains(meta.Tags, "helper")

	if isHelper && meta.SpecRef != nil {
		return &diag.SpecRefOnHelperError{
			File:       file,
			Line:       tracker.specRefLine,
			Column:     tracker.specRefColumn,
			SpecRef:    *meta.SpecRef,
			Suggestion: "remove the Spec-Ref key from helper stories",
		}
	}

	if !isHelper && meta.SpecRef == nil {
		return &diag.MissingSpecRefError{
			File:       file,
			Line:       meta.Position.Line,
			Column:     meta.Position.Column,
			Suggestion: "add 'Spec-Ref: <section>' or add the 'helper' tag",
		}
	}

	return nil
}

// parseMetaEntry reads a TokenMetaKey, TokenColon, TokenValue triple from
// the token stream. The TokenIndent has already been consumed.
func (p *parser) parseMetaEntry() (metaEntry, error) {
	keyTok := p.lex.Next()
	if keyTok.Kind != lex.TokenMetaKey {
		return metaEntry{}, fmt.Errorf(
			fmtPosExpected,
			p.file, keyTok.Line, keyTok.Column, errExpectedMetaKey, keyTok.Kind,
		)
	}

	// The lexer always gives the key, the colon and the value together.
	_, valTok := p.lex.Next(), p.lex.Next()

	return metaEntry{
		key:    strings.TrimSpace(keyTok.Literal),
		value:  strings.TrimSpace(valTok.Literal),
		line:   valTok.Line,
		column: valTok.Column,
	}, nil
}

// splitList returns the comma-separated items of value, trimmed and without
// the empty ones.
func splitList(value string) []string {
	var items []string

	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}

	return items
}
