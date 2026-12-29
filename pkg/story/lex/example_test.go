// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package lex_test

import (
	"fmt"

	"github.com/evcorehq/octane/pkg/story/lex"
)

// Read the tokens of a line, until the end of the file.
func ExampleTokenizer() {
	tokens := lex.NewLexer("waits.story", []byte("Meta\n    Id: station_waits\n"))

	for token := tokens.Next(); token.Kind != lex.TokenEOF; token = tokens.Next() {
		fmt.Printf("%d:%d %q\n", token.Line, token.Column, token.Literal)
	}
	// Output:
	// 1:1 "Meta"
	// 2:1 "    "
	// 2:5 "Id"
	// 2:7 ":"
	// 2:9 "station_waits"
}
