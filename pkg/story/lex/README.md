# lex

```go
import "github.com/evcorehq/octane/pkg/story/lex"
```

Package lex defines the token types and lexer interface for the .story DSL. This
package is a leaf in the dependency graph: it imports nothing from the octane
module and relies only on the standard library.

Most programs need the function Parse of the package story, not this package.
Use a [Tokenizer] for a tool that needs each token and its position, such as one
that colors the text of a story.

## Example

Read the tokens of a line, until the end of the file.

```go
tokens := lex.NewLexer("waits.story", []byte("Meta\n    Id: station_waits\n"))

for token := tokens.Next(); token.Kind != lex.TokenEOF; token = tokens.Next() {
    fmt.Printf("%d:%d %q\n", token.Line, token.Column, token.Literal)
}
```

Output:

```text
1:1 "Meta"
2:1 "    "
2:5 "Id"
2:7 ":"
2:9 "station_waits"
```

## Reference

| Name | What it is |
| --- | --- |
| [`Token`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#Token) | Token is the smallest unit produced by the lexer. |
| [`TokenKind`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenKind) | TokenKind identifies the type of a lexical token produced by the lexer. |
| [`TokenIllegal`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenIllegal) | TokenIllegal represents an unrecognised byte sequence. |
| [`TokenEOF`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenEOF) | TokenEOF signals the end of the input. |
| [`TokenIndent`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenIndent) | TokenIndent represents the leading spaces, four or more, at the start of an indented line. |
| [`TokenMeta`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenMeta) | TokenMeta introduces the Meta section. |
| [`TokenBackground`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenBackground) | TokenBackground introduces the Background section. |
| [`TokenSetup`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenSetup) | TokenSetup introduces the Setup section. |
| [`TokenScenario`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenScenario) | TokenScenario introduces a Scenario section. |
| [`TokenTeardown`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenTeardown) | TokenTeardown introduces the Teardown section. |
| [`TokenParallel`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenParallel) | TokenParallel introduces a parallel multi-station block (reserved for future use). |
| [`TokenEndParallel`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenEndParallel) | TokenEndParallel closes a parallel multi-station block (reserved for future use). |
| [`TokenGiven`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenGiven) | TokenGiven introduces a precondition step. |
| [`TokenWhen`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenWhen) | TokenWhen introduces an action step. |
| [`TokenThen`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenThen) | TokenThen introduces an expected-outcome step. |
| [`TokenAnd`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenAnd) | TokenAnd continues the preceding step kind. |
| [`TokenBut`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenBut) | TokenBut introduces a negative continuation of the preceding step kind. |
| [`TokenMetaKey`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenMetaKey) | TokenMetaKey represents a meta-header identifier such as "Name", "Id", "Spec-Ref", or "Tags". |
| [`TokenColon`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenColon) | TokenColon represents the ':' separator between a meta key and its value. |
| [`TokenValue`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenValue) | TokenValue represents the trimmed text after the colon on a meta line. |
| [`TokenText`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#TokenText) | TokenText represents the verbatim step text that follows a step keyword. |
| [`Tokenizer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#Tokenizer) | Tokenizer splits the source bytes of a .story file into tokens. |
| [`NewLexer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#NewLexer) | NewLexer returns a \*Tokenizer that tokenises src. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Tokenizer]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#Tokenizer
