// SPDX-License-Identifier: MIT

// Package lex defines the token types and lexer interface for the .story
// DSL. This package is a leaf in the dependency graph: it imports nothing
// from the octane module and relies only on the standard library.
package lex

import (
	"bytes"
	"strings"
)

// TokenKind identifies the type of a lexical token produced by the lexer.
type TokenKind int

const (
	// TokenIllegal represents an unrecognised byte sequence.
	TokenIllegal TokenKind = iota

	// TokenEOF signals the end of the input.
	TokenEOF

	// TokenNewline represents a single newline character (after CRLF
	// normalisation to LF).
	TokenNewline

	// TokenComment represents a comment line starting with '#', up to
	// but not including the terminating newline.
	TokenComment

	// TokenIndent represents leading whitespace (exactly four spaces)
	// at the start of an indented line.
	TokenIndent

	// --- Section-level keywords (appear at column 1, unindented) ---

	// TokenMeta introduces the Meta section.
	TokenMeta

	// TokenBackground introduces the Background section.
	TokenBackground

	// TokenSetup introduces the Setup section.
	TokenSetup

	// TokenScenario introduces a Scenario section.
	TokenScenario

	// TokenTeardown introduces the Teardown section.
	TokenTeardown

	// TokenParallel introduces a parallel multi-station block (reserved
	// for future use).
	TokenParallel

	// TokenEndParallel closes a parallel multi-station block (reserved
	// for future use).
	TokenEndParallel

	// --- Step keywords (appear indented inside a section body) ---

	// TokenGiven introduces a precondition step.
	TokenGiven

	// TokenWhen introduces an action step.
	TokenWhen

	// TokenThen introduces an expected-outcome step.
	TokenThen

	// TokenAnd continues the preceding step kind.
	TokenAnd

	// TokenBut introduces a negative continuation of the preceding step kind.
	TokenBut

	// --- Meta-section tokens ---

	// TokenMetaKey represents a meta-header identifier such as "Name",
	// "Id", "Spec-Ref", or "Tags".
	TokenMetaKey

	// TokenColon represents the ':' separator between a meta key and
	// its value.
	TokenColon

	// TokenValue represents the trimmed text after the colon on a meta
	// line.
	TokenValue

	// --- Step text ---

	// TokenText represents the verbatim step text that follows a step
	// keyword.
	TokenText
)

// String returns a human-readable name for the token kind, or "Unknown". The
// returned string is useful in error messages and debug output.
func (k TokenKind) String() string {
	names := map[TokenKind]string{
		TokenIllegal:     "Illegal",
		TokenEOF:         "EOF",
		TokenNewline:     "Newline",
		TokenComment:     "Comment",
		TokenIndent:      "Indent",
		TokenMeta:        "Meta",
		TokenBackground:  "Background",
		TokenSetup:       "Setup",
		TokenScenario:    "Scenario",
		TokenTeardown:    "Teardown",
		TokenParallel:    "Parallel",
		TokenEndParallel: "EndParallel",
		TokenGiven:       "Given",
		TokenWhen:        "When",
		TokenThen:        "Then",
		TokenAnd:         "And",
		TokenBut:         "But",
		TokenMetaKey:     "MetaKey",
		TokenColon:       "Colon",
		TokenValue:       "Value",
		TokenText:        "Text",
	}

	if name, ok := names[k]; ok {
		return name
	}

	return "Unknown"
}

// Token is the smallest unit produced by the lexer. Each token carries its
// kind, the exact source bytes that comprise it, and the 1-based line and
// column where it begins.
type Token struct {
	// Kind identifies the token type.
	Kind TokenKind

	// Literal holds the exact source bytes for this token.
	Literal string

	// Line is the 1-based line number where the token starts.
	Line int

	// Column is the 1-based byte offset from the start of the line
	// where the token starts.
	Column int
}

// Lexer tokenises a .story source byte slice. Implementations must
// normalise CRLF to LF before tokenising. After TokenEOF is returned,
// every subsequent call to Next must also return TokenEOF.
type Lexer interface {
	// Next returns the next token. After TokenEOF is returned,
	// subsequent calls continue to return TokenEOF.
	Next() Token

	// Peek returns the next token without consuming it. Consecutive
	// calls to Peek without an intervening Next return the same token.
	Peek() Token
}

// Tokenizer is the concrete byte-stream implementation of the Lexer
// interface.
//
// A single source line may produce multiple tokens (e.g. an indented meta
// entry emits TokenIndent, TokenMetaKey, TokenColon, TokenValue). The
// queue field holds pre-computed tokens that will be returned by
// subsequent calls to Next before scan() is invoked again.
type Tokenizer struct {
	src   []byte
	pos   int
	line  int
	col   int
	queue []Token // FIFO of pre-scanned tokens not yet consumed

	// inSteps is true below a section that holds steps. There a colon does
	// not make a meta entry: it is part of the text of a step.
	inSteps bool
}

// NewLexer returns a *Tokenizer that tokenises src. The first parameter,
// the name of the file, is not used. CRLF sequences in src are normalised to LF
// before any tokenisation occurs; a lone \r stays as it is.
func NewLexer(_ string, src []byte) *Tokenizer {
	return &Tokenizer{
		src:  bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n")),
		line: 1,
		col:  1,
	}
}

// Ensure *Tokenizer satisfies the Lexer interface at compile time.
var _ Lexer = (*Tokenizer)(nil)

// Peek returns the next token without consuming it. Repeated calls without
// an intervening Next return the same token.
func (l *Tokenizer) Peek() Token {
	tok := l.Next()
	l.queue = append([]Token{tok}, l.queue...)

	return tok
}

// Next returns the next token and advances the lexer position. After
// TokenEOF is first returned, every subsequent call also returns
// TokenEOF.
func (l *Tokenizer) Next() Token {
	if len(l.queue) > 0 {
		tok := l.queue[0]
		l.queue = l.queue[1:]

		return tok
	}

	return l.scan()
}

// scan reads from the current byte position and returns the next logical
// token. It may enqueue additional tokens into l.queue for multi-token
// lines before returning.
func (l *Tokenizer) scan() Token {
	for {
		if l.pos >= len(l.src) {
			return l.eofToken()
		}

		nextByte := l.src[l.pos]

		switch nextByte {
		case '\n':
			// Blank line — skip silently and continue.
			l.advance()

		case '#':
			return l.scanComment()

		case ' ':
			return l.scanIndentedLine()

		case '\t':
			return l.scanIllegalByte()

		default:
			return l.scanSectionLine()
		}
	}
}

// scanComment emits TokenComment for a line beginning with '#'. The
// literal includes the '#' and all bytes through the end of the line.
// The terminating newline is consumed but not emitted.
func (l *Tokenizer) scanComment() Token {
	return l.scanLine(TokenComment)
}

// scanLine consumes the rest of the line, with its newline, and returns it as
// one token of kind.
func (l *Tokenizer) scanLine(kind TokenKind) Token {
	tok := Token{Kind: kind, Line: l.line, Column: l.col}
	start := l.pos

	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.advance()
	}

	tok.Literal = string(l.src[start:l.pos])
	l.consumeNewline()

	return tok
}

// indentWidth is the exact number of spaces that constitute one level of
// indentation in the .story grammar (ADR 0006).
const indentWidth = 4

// scanIndentedLine handles a line whose first character is a space.
// The minimum valid indentation is exactly 4 spaces (one indent level);
// lines with more spaces are sub-indented continuation lines (e.g. Depends
// sub-entries). Lines with fewer than 4 leading spaces are TokenIllegal.
//
// The TokenIndent literal carries all leading spaces so callers can
// determine the indentation depth (len(tok.Literal) / indentWidth).
func (l *Tokenizer) scanIndentedLine() Token {
	startLine, startCol := l.line, l.col

	count := l.countLeadingSpaces()

	if count < indentWidth {
		return l.scanLine(TokenIllegal)
	}

	return l.scanProperlyIndented(startLine, startCol, count)
}

// scanProperlyIndented handles a line with at least four leading spaces.
// It dispatches to blank-line, comment, step-keyword, or meta-entry
// handling.
func (l *Tokenizer) scanProperlyIndented(
	startLine, startCol, count int,
) Token {
	indentLiteral := strings.Repeat(" ", count)

	for range count {
		l.advance()
	}

	indentTok := Token{
		Kind:    TokenIndent,
		Literal: indentLiteral,
		Line:    startLine,
		Column:  startCol,
	}

	// Blank indented line (only spaces before newline / EOF).
	if l.pos >= len(l.src) || l.src[l.pos] == '\n' {
		l.consumeNewline()

		return Token{
			Kind:    TokenIllegal,
			Literal: indentLiteral,
			Line:    startLine,
			Column:  startCol,
		}
	}

	// Comment after indent — emit TokenIndent and let next scan() pick
	// up the '#'.
	if l.src[l.pos] == '#' {
		return indentTok
	}

	// Try step keywords first.
	if keyword, text, ok := l.tryStepKeyword(); ok {
		l.enqueue(keyword, text)

		return indentTok
	}

	// A line with no keyword below a section with steps continues a step, or
	// is a bare action. The parser decides.
	if l.inSteps {
		l.enqueue(l.scanLine(TokenIllegal))

		return indentTok
	}

	// Otherwise treat as a meta entry: Key: Value.
	return l.scanMetaEntry(indentTok)
}

// tryStepKeyword checks whether the current position starts with one of
// the five step keywords. If so, it consumes the line, and returns the keyword
// and the text after it.
func (l *Tokenizer) tryStepKeyword() (keyword, text Token, ok bool) {
	for _, kind := range []TokenKind{TokenGiven, TokenWhen, TokenThen, TokenAnd, TokenBut} {
		keyword = Token{Kind: kind, Literal: kind.String(), Line: l.line, Column: l.col}

		// A space or the end of the line follows the keyword.
		after, ok := bytes.CutPrefix(l.src[l.pos:], []byte(keyword.Literal))
		if !ok || (len(after) > 0 && after[0] != ' ' && after[0] != '\n') {
			continue
		}

		l.consumeBytes(len(keyword.Literal))
		l.skipSpace()

		return keyword, l.scanText(), true
	}

	return Token{}, Token{}, false
}

// scanMetaEntry scans a meta-entry line of the form "Key: Value" after
// the 4-space indent has already been consumed. It enqueues
// TokenMetaKey, TokenColon, and TokenValue and returns TokenIndent.
//
// If no colon is found on the line, a TokenIllegal is returned instead.
func (l *Tokenizer) scanMetaEntry(indentTok Token) Token {
	line, _, _ := bytes.Cut(l.src[l.pos:], []byte("\n"))

	key, _, ok := bytes.Cut(line, []byte(":"))
	if !ok {
		return l.scanLine(TokenIllegal)
	}

	keyTok := Token{Kind: TokenMetaKey, Literal: string(key), Line: l.line, Column: l.col}
	l.consumeBytes(len(key))

	colonTok := Token{Kind: TokenColon, Literal: ":", Line: l.line, Column: l.col}
	l.advance() // consume ':'

	valueTok := l.scanLine(TokenValue)
	valueTok.Literal = strings.TrimSpace(valueTok.Literal)

	l.enqueue(keyTok, colonTok, valueTok)

	return indentTok
}

// endsKeyword reports whether a section keyword that ends at end is a whole
// word: a colon or the end of the line comes next. Without this check the text
// after the keyword would go unseen, as in "Scenario without a colon".
func (l *Tokenizer) endsKeyword(end int) bool {
	line, _, _ := bytes.Cut(l.src[end:], []byte("\n"))

	return bytes.HasPrefix(line, []byte(":")) || len(bytes.TrimSpace(line)) == 0
}

// scanSectionLine handles an unindented line. It tries to match one of
// the section-level keywords. After the keyword it may find a colon and
// trailing text (Scenario lines). Unknown content produces TokenIllegal.
func (l *Tokenizer) scanSectionLine() Token {
	type sectionEntry struct {
		text string
		kind TokenKind
	}

	// End-Parallel must precede Parallel to avoid prefix mis-match.
	sections := [...]sectionEntry{
		{"End-Parallel", TokenEndParallel},
		{"Background", TokenBackground},
		{"Teardown", TokenTeardown},
		{"Parallel", TokenParallel},
		{"Scenario", TokenScenario},
		{"Setup", TokenSetup},
		{"Meta", TokenMeta},
	}

	kwLine, kwCol := l.line, l.col

	for _, sect := range sections {
		if !bytes.HasPrefix(l.src[l.pos:], []byte(sect.text)) || !l.endsKeyword(l.pos+len(sect.text)) {
			continue
		}

		l.consumeBytes(len(sect.text))
		l.inSteps = sect.kind != TokenMeta

		kwTok := Token{
			Kind:    sect.kind,
			Literal: sect.text,
			Line:    kwLine,
			Column:  kwCol,
		}

		l.consumeSectionLineRemainder()

		return kwTok
	}

	// Unknown unindented content.
	return l.scanLine(TokenIllegal)
}

// consumeSectionLineRemainder handles the rest of an unindented section-
// keyword line. If the next byte is ':' it emits TokenColon and TokenText;
// otherwise only spaces are left, and it consumes them and the newline.
func (l *Tokenizer) consumeSectionLineRemainder() {
	if l.pos >= len(l.src) || l.src[l.pos] != ':' {
		l.scanLine(TokenIllegal) // endsKeyword found only spaces

		return
	}

	colonTok := Token{Kind: TokenColon, Literal: ":", Line: l.line, Column: l.col}
	l.advance() // consume ':'
	l.skipSpace()

	l.enqueue(colonTok, l.scanText())
}

// scanText returns the rest of the line as a TokenText, without the
// whitespace around it.
func (l *Tokenizer) scanText() Token {
	tok := l.scanLine(TokenText)
	tok.Literal = strings.TrimSpace(tok.Literal)

	return tok
}

// skipSpace consumes one space, when there is one.
func (l *Tokenizer) skipSpace() {
	if l.pos < len(l.src) && l.src[l.pos] == ' ' {
		l.advance()
	}
}

// scanIllegalByte emits TokenIllegal for a single forbidden byte (e.g. tab).
func (l *Tokenizer) scanIllegalByte() Token {
	startLine, startCol := l.line, l.col
	b := l.src[l.pos]
	l.advance()

	return Token{
		Kind:    TokenIllegal,
		Literal: string([]byte{b}),
		Line:    startLine,
		Column:  startCol,
	}
}

// eofToken returns a TokenEOF positioned at the current (past-the-end)
// location.
func (l *Tokenizer) eofToken() Token {
	return Token{
		Kind:    TokenEOF,
		Literal: "",
		Line:    l.line,
		Column:  l.col,
	}
}

// advance moves the cursor forward by one byte and updates the line and
// column counters. A '\n' byte increments the line counter and resets the
// column to 1 for the next byte.
func (l *Tokenizer) advance() {
	if l.pos >= len(l.src) {
		return
	}

	if l.src[l.pos] == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}

	l.pos++
}

// consumeNewline advances past a '\n' if the current byte is a newline.
func (l *Tokenizer) consumeNewline() {
	if l.pos < len(l.src) && l.src[l.pos] == '\n' {
		l.advance()
	}
}

// consumeBytes advances the cursor by exactly n bytes.
func (l *Tokenizer) consumeBytes(n int) {
	for range n {
		l.advance()
	}
}

// countLeadingSpaces returns the number of consecutive space bytes at the
// current position without advancing the cursor.
func (l *Tokenizer) countLeadingSpaces() int {
	count := 0

	for l.pos+count < len(l.src) && l.src[l.pos+count] == ' ' {
		count++
	}

	return count
}

// enqueue appends tokens to the back of the lookahead queue.
func (l *Tokenizer) enqueue(toks ...Token) {
	l.queue = append(l.queue, toks...)
}
