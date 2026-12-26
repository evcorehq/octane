// SPDX-License-Identifier: MIT

// Package pattern implements the {name:type} placeholder parser
// for OCTANE keyword patterns.
//
// A keyword pattern is a string composed of two kinds of segments:
// literal text (matched case-insensitively against step text) and
// typed placeholders of the form {name:type}. [Parse] splits a
// pattern string into an ordered slice of [Token] values so that
// the pattern matcher (see match.go) and the type coercer (see
// coerce.go) can operate on structured data rather than raw
// strings.
//
// Supported placeholder types are: string, int, float, bool,
// duration, station, and any. Any other type token is rejected
// with an error at parse time so that registration-time failures
// surface before any step is executed.
package pattern

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Sentinel errors returned by Parse.
var (
	errBareCloseBrace   = errors.New("unexpected '}'")
	errUnclosedBrace    = errors.New("unclosed '{'")
	errEmptyPattern     = errors.New("pattern must not be empty")
	errEmptyPlaceholder = errors.New("empty placeholder")
	errMissingColon     = errors.New(
		"placeholder is missing the colon separator; use {name:type} syntax",
	)
	errEmptyName = errors.New("placeholder has an empty name")
	errEmptyType = errors.New(
		"placeholder has an empty type; " +
			"supported types: string, int, float, bool, duration, station, any",
	)
	errDuplicateName = errors.New("another placeholder has the same name")
	errUnknownType   = errors.New(
		"placeholder declares unknown type; " +
			"supported types: string, int, float, bool, duration, station, any",
	)
)

// Kind indicates whether a [Token] represents a literal segment or
// a typed placeholder.
type Kind int

const (
	// KindLiteral marks a token whose text must match the step
	// verbatim (case-insensitively, with flexible whitespace).
	KindLiteral Kind = iota + 1

	// KindPlaceholder marks a token that captures one word from
	// the step text and coerces it to the declared [PlaceholderType].
	KindPlaceholder
)

// fmtPlaceholderError is the format of the error for a malformed placeholder.
const fmtPlaceholderError = "placeholder %q: %w in pattern %q"

// String returns a human-readable label for the Kind value.
func (k Kind) String() string {
	switch k {
	case KindLiteral:
		return "literal"
	case KindPlaceholder:
		return "placeholder"
	default:
		return "unknown"
	}
}

// PlaceholderType is the type declared inside a {name:type}
// placeholder. OCTANE supports exactly seven placeholder types;
// any other value is rejected by [Parse].
type PlaceholderType string

const (
	// TypeString accepts any whitespace-delimited token, or a
	// double-quoted value that may hold spaces. Coerce removes the
	// quotes.
	TypeString PlaceholderType = "string"

	// TypeInt accepts a token that can be parsed as a base-10
	// integer (no fraction, no exponent).
	TypeInt PlaceholderType = "int"

	// TypeFloat accepts a token that can be parsed as a
	// float64 (decimal notation, no complex or scientific
	// notation for v1).
	TypeFloat PlaceholderType = "float"

	// TypeBool accepts "true" or "false" (case-insensitive).
	TypeBool PlaceholderType = "bool"

	// TypeDuration accepts tokens parseable by
	// [time.ParseDuration] (e.g., "30s", "1m30s", "500ms"), or a
	// number and a unit in words (e.g., "30 seconds", "1 minute").
	TypeDuration PlaceholderType = "duration"

	// TypeStation accepts any whitespace-delimited token and
	// signals to the resolver that the captured value is a
	// station handle to be looked up in the runtime state. The
	// wire representation is a Go string; the semantic distinction
	// allows the resolver to validate handle existence.
	TypeStation PlaceholderType = "station"

	// TypeAny accepts any whitespace-delimited token, or a JSON
	// array or object that holds spaces (from "[" or "{" to the
	// matching closing bracket), and stores it as a raw string
	// without coercion. Use sparingly; prefer a concrete type
	// whenever the expected form is known.
	TypeAny PlaceholderType = "any"
)

// isValid reports whether t is one of the supported placeholder types.
func (t PlaceholderType) isValid() bool {
	switch t {
	case TypeString, TypeInt, TypeFloat, TypeBool, TypeDuration, TypeStation, TypeAny:
		return true
	default:
		return false
	}
}

// Token is one segment of a parsed keyword pattern. Every pattern
// is a slice of tokens in left-to-right order; the matcher
// consumes step-text words against the token sequence.
//
// For a [KindLiteral] token only [Token.Text] is meaningful.
// For a [KindPlaceholder] token [Token.Name] and [Token.Type]
// carry the placeholder's name and declared type; [Token.Text] is
// set to the raw placeholder string (e.g., "{count:int}") for
// diagnostic use.
type Token struct {
	// Kind distinguishes a literal segment from a typed
	// placeholder.
	Kind Kind

	// Text is the raw string for this token as it appeared in
	// the pattern. For literals it is the literal word sequence;
	// for placeholders it is the full "{name:type}" string.
	Text string

	// Name is the placeholder name (e.g., "count" in
	// {count:int}). Empty for literal tokens.
	Name string

	// Type is the declared placeholder type. Zero for literal
	// tokens.
	Type PlaceholderType
}

// Parse splits a keyword pattern string into an ordered slice of
// [Token] values. It returns an error if the pattern contains any
// malformed placeholder.
//
// A placeholder is malformed when:
//   - it is empty (i.e., "{}").
//   - the colon separator is missing (i.e., "{name}").
//   - the name part is empty (i.e., "{:type}").
//   - the type part is empty (i.e., "{name:}").
//   - the type is not one of the seven supported values.
//   - another placeholder has the same name.
//   - a '{' is opened but never closed.
//
// Literal segments may contain any rune except '{' and '}'. A
// bare '}' with no preceding '{' is also an error.
//
// The returned slice is safe for concurrent read access.
func Parse(pattern string) ([]Token, error) {
	var tokens []Token

	for rest := pattern; rest != ""; {
		brace := strings.IndexAny(rest, "{}")
		if brace == -1 {
			tokens = appendLiteral(tokens, rest)

			break
		}

		if rest[brace] == '}' {
			return nil, fmt.Errorf(
				"%w at position %d in pattern %q",
				errBareCloseBrace,
				len(pattern)-len(rest)+brace,
				pattern,
			)
		}

		tokens = appendLiteral(tokens, rest[:brace])

		inner, after, ok := strings.Cut(rest[brace+1:], "}")
		if !ok {
			return nil, fmt.Errorf("%w in pattern %q", errUnclosedBrace, pattern)
		}

		tok, err := parsePlaceholder(inner, pattern)
		if err != nil {
			return nil, err
		}

		if slices.ContainsFunc(tokens, func(other Token) bool { return other.Name == tok.Name }) {
			return nil, fmt.Errorf(fmtPlaceholderError, tok.Text, errDuplicateName, pattern)
		}

		tokens = append(tokens, tok)
		rest = after
	}

	if len(tokens) == 0 {
		return nil, errEmptyPattern
	}

	return tokens, nil
}

// appendLiteral appends the literal segment raw to tokens, without the
// whitespace around it. It appends nothing for a segment of whitespace only.
func appendLiteral(tokens []Token, raw string) []Token {
	text := strings.TrimSpace(raw)
	if text == "" {
		return tokens
	}

	return append(tokens, Token{Kind: KindLiteral, Text: text})
}

// parsePlaceholder parses the "name:type" text between two braces and
// returns the corresponding [Token]. The fullPattern parameter is
// used only to produce human-readable error messages.
func parsePlaceholder(inner, fullPattern string) (Token, error) {
	raw := "{" + inner + "}"

	if inner == "" {
		return Token{}, fmt.Errorf("%w %q in pattern %q", errEmptyPlaceholder, raw, fullPattern)
	}

	name, typePart, ok := strings.Cut(inner, ":")
	pType := PlaceholderType(typePart)

	switch {
	case !ok:
		return Token{}, fmt.Errorf(fmtPlaceholderError, raw, errMissingColon, fullPattern)
	case name == "":
		return Token{}, fmt.Errorf(fmtPlaceholderError, raw, errEmptyName, fullPattern)
	case typePart == "":
		return Token{}, fmt.Errorf(fmtPlaceholderError, raw, errEmptyType, fullPattern)
	case !pType.isValid():
		return Token{}, fmt.Errorf(
			"placeholder %q type %q: %w in pattern %q",
			raw,
			typePart,
			errUnknownType,
			fullPattern,
		)
	default:
		return Token{Kind: KindPlaceholder, Text: raw, Name: name, Type: pType}, nil
	}
}
