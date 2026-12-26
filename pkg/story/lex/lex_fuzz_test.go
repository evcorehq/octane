// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package lex_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/story/lex"
)

// FuzzLexer checks the tokens of any text: Peek gives the token of the next
// Next, no token starts before the one before it, each token is where its line
// and column say, and the text ends.
func FuzzLexer(f *testing.F) {
	for _, seed := range []string{
		"",
		"Meta\n    Name: x\n    Id: x\n\nScenario: s\n    When  action\n",
		"Meta\r\n    Name: x\r\n",
		"# comment\n    # comment\n",
		"Scenario:\n    Given a:b\n      {\"a\": 1}\n",
		"\t\n  short\n     \n",
		"End-Parallel\nParallel\nSetup\nTeardown\nBackground\n",
		"Metaphor: x\n",
		"\x00\xff\r",
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		lexer := lex.NewLexer("fuzz.story", src)
		lines := strings.Split(string(bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))), "\n")

		var last lex.Token

		// Each token but the last takes a byte, or is the empty text after a
		// keyword.
		for range 2*len(src) + 1 {
			peeked := lexer.Peek()
			token := lexer.Next()

			if peeked != token {
				t.Fatalf("Peek = %+v, Next = %+v", peeked, token)
			}

			if token.Line < last.Line || (token.Line == last.Line && token.Column < last.Column) {
				t.Fatalf("%+v comes after %+v", token, last)
			}

			if token.Kind == lex.TokenEOF {
				if again := lexer.Next(); again != token {
					t.Fatalf("after EOF: %+v", again)
				}

				return
			}

			rest := lines[token.Line-1][token.Column-1:]
			if !strings.HasPrefix(strings.TrimSpace(rest), strings.TrimSpace(token.Literal)) {
				t.Fatalf("%+v is not at its place: %q", token, rest)
			}

			last = token
		}

		t.Fatal("the lexer does not end")
	})
}
