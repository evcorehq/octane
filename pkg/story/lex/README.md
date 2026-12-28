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
| [`Tokenizer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#Tokenizer) | Tokenizer splits the source bytes of a .story file into tokens. |
| [`NewLexer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#NewLexer) | NewLexer returns a \*Tokenizer that tokenises src. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `pkgreadme`._

[Tokenizer]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/lex#Tokenizer
