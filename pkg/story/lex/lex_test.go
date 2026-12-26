// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package lex_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/story/lex"
)

// tokens lists the tokens of text up to the end, each as
// "line:column kind literal".
func tokens(text string) []string {
	lexer := lex.NewLexer("test.story", []byte(text))

	var list []string

	for {
		token := lexer.Next()
		list = append(list, fmt.Sprintf("%d:%d %s %q", token.Line, token.Column, token.Kind, token.Literal))

		if token.Kind == lex.TokenEOF {
			return list
		}
	}
}

func TestLexer(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		text string
		want []string
	}{
		"empty": {"", []string{`1:1 EOF ""`}},
		"sections": {"Meta\n\nBackground\nSetup  \nScenario\nTeardown\nParallel\nEnd-Parallel\n", []string{
			`1:1 Meta "Meta"`,
			`3:1 Background "Background"`,
			`4:1 Setup "Setup"`,
			`5:1 Scenario "Scenario"`,
			`6:1 Teardown "Teardown"`,
			`7:1 Parallel "Parallel"`,
			`8:1 EndParallel "End-Parallel"`,
			`9:1 EOF ""`,
		}},
		"scenario_title": {"Scenario: My Title\n", []string{
			`1:1 Scenario "Scenario"`,
			`1:9 Colon ":"`,
			`1:11 Text "My Title"`,
			`2:1 EOF ""`,
		}},
		"crlf":    {"Meta\r\n", []string{`1:1 Meta "Meta"`, `2:1 EOF ""`}},
		"comment": {"# a comment\n", []string{`1:1 Comment "# a comment"`, `2:1 EOF ""`}},
		"meta_entry": {"    Tags:   boot  \n", []string{
			`1:1 Indent "    "`,
			`1:5 MetaKey "Tags"`,
			`1:9 Colon ":"`,
			`1:10 Value "boot"`,
			`2:1 EOF ""`,
		}},
		"steps": {"    Given a\n    When b\n    Then c\n    And d\n    But e\n", []string{
			`1:1 Indent "    "`,
			`1:5 Given "Given"`,
			`1:11 Text "a"`,
			`2:1 Indent "    "`,
			`2:5 When "When"`,
			`2:10 Text "b"`,
			`3:1 Indent "    "`,
			`3:5 Then "Then"`,
			`3:10 Text "c"`,
			`4:1 Indent "    "`,
			`4:5 And "And"`,
			`4:9 Text "d"`,
			`5:1 Indent "    "`,
			`5:5 But "But"`,
			`5:9 Text "e"`,
			`6:1 EOF ""`,
		}},
		"step_no_text": {"    Given\n", []string{
			`1:1 Indent "    "`,
			`1:5 Given "Given"`,
			`1:10 Text ""`,
			`2:1 EOF ""`,
		}},
		"keyword_boundary": {"    Andromeda galaxy\n", []string{`1:5 Illegal "Andromeda galaxy"`, `2:1 EOF ""`}},
		"no_colon":         {"    NoColonHere\n", []string{`1:5 Illegal "NoColonHere"`, `2:1 EOF ""`}},
		"tab": {"\tGiven something\n", []string{
			`1:1 Illegal "\t"`,
			`1:2 Illegal "Given something"`,
			`2:1 EOF ""`,
		}},
		"two_spaces":     {"  Given something\n", []string{`1:1 Illegal "  Given something"`, `2:1 EOF ""`}},
		"blank_indented": {"    \n", []string{`1:1 Illegal "    "`, `2:1 EOF ""`}},
		"not_a_section":  {"NotAKeyword\n", []string{`1:1 Illegal "NotAKeyword"`, `2:1 EOF ""`}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tokens(test.text); !slices.Equal(got, test.want) {
				t.Errorf("tokens of %q = %q, want %q", test.text, got, test.want)
			}
		})
	}
}

// A line that only starts with a section keyword is illegal: the rest of it
// must not go unseen.
func TestLexer_sectionKeywordIsWholeWord(t *testing.T) {
	t.Parallel()

	for _, line := range []string{
		"Metaphor: x", "Setups", "Scenarios: x", "Scenario without a colon", "End-Parallels", "Setup # comment",
	} {
		want := lex.Token{Kind: lex.TokenIllegal, Literal: line, Line: 1, Column: 1}
		if got := lex.NewLexer("test.story", []byte(line+"\n")).Next(); got != want {
			t.Errorf("%q: %+v, want %+v", line, got, want)
		}
	}
}
