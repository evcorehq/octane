// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The elements of a list match in any order, so the first one that fits is not
// always the right one. A name keeps one value in the whole list. A value that no
// message of a CSMS can match is a mistake in the story.
func Test_match(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ want, got, err string }{
		{`["<any>", "A"]`, `["A", "B", "C"]`, ""},
		{`["<B|C>", "<A|B>", "B"]`, `["A", "B", "C"]`, ""},
		{`["<first>", "A", "B"]`, `["A", "B", "C"]`, ""},
		{
			`[{"id": "<id>", "k": "A"}, {"id": "<id>", "k": "B"}]`,
			`[{"id": 1, "k": "A"}, {"id": 2, "k": "A"}, {"id": 2, "k": "B"}]`, "",
		},
		{`["A", "A"]`, `["A", "B", "C"]`, "number 2 of the story"},
		{`["<any>", "<any>", "A", "A"]`, `["A", "B", "C", "D"]`, "number 4 of the story"},
		{`["<one>", "<one>"]`, `["A", "B", "C"]`, "number 2 of the story"},
		{`[{"a": 1}, "<any>"]`, `["A", "B", "C"]`, "number 1 of the story"},
		{`["<any>", "<none>"]`, `["A"]`, ""},
		{`["<none>", "A"]`, `["A", "B"]`, "only at the end"},
		{`{"a": "<none>"}`, `{}`, ""},
		{`{"a": "<none|A>"}`, `{}`, ""},
		{`{"a": "<none|A>"}`, `{"a": "A"}`, ""},
		{`{"a": "<none|A>"}`, `{"a": "B"}`, "one of none|A"},
		{`{"a": "<A|B>"}`, `{}`, "a is missing"},
		{`["<each>", {"a": "<any>"}]`, `[{"a": 1}, {"a": 2}]`, ""},
		{`["<each>", {"a": 1}]`, `[{"a": 1}, {"a": 2}]`, "value.a is 2, want 1"},
		{`["<each>", "<any>"]`, `[]`, "value is an empty list"},
		{`["<each>"]`, `["A"]`, "must have one element after it"},
		{`["<each>", "A", "B"]`, `["A"]`, "must have one element after it"},
		{`["A", "<each>"]`, `["A"]`, "must have one element after it"},
		{`{"a": "<each>"}`, `{"a": "A"}`, "must have one element after it"},
		{`{"a": "<one>", "b": "<two!one>"}`, `{"a": 1, "b": 2}`, ""},
		{`{"a": "<one>", "b": "<two!one>"}`, `{"a": 1, "b": 1}`, "b is 1, want a value other than <one>"},
		{`{"a": "<two!one>"}`, `{"a": 1}`, "the story keeps no value: <one>"},
		{`"<now>"`, `"1999-01-01T00:00:00Z"`, "did not give its current time"},
		{`"<now>"`, `7`, "want a dateTime"},
		{`[{"at": "<now-60s>"}]`, `[{"at": "1999-01-01T00:00:00Z"}]`, "only a payload that a step sends"},
	} {
		want, err := readObject([]byte(`{"value": ` + test.want + `}`))
		if err != nil {
			t.Fatal(err)
		}

		got, err := readObject([]byte(`{"value": ` + test.got + `}`))
		if err != nil {
			t.Fatal(err)
		}

		err = match(mock.NewMockState(), "CP01", want, got)

		if test.err == "" && err != nil {
			t.Errorf("match(%s, %s): %v", test.want, test.got, err)
		}

		if test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)) {
			t.Errorf("match(%s, %s): error %v, want %q", test.want, test.got, err, test.err)
		}
	}
}

// A list that cannot match gives its answer at once.
func Test_match_longList(t *testing.T) {
	t.Parallel()

	want := `["<any>"` + strings.Repeat(`, "<A|B>"`, 40) + `]`
	got := `["C", "C"` + strings.Repeat(`, "A"`, 39) + `]`

	wanted, _ := readObject([]byte(`{"value": ` + want + `}`))
	given, _ := readObject([]byte(`{"value": ` + got + `}`))

	if err := match(mock.NewMockState(), "CP01", wanted, given); err == nil {
		t.Error("39 elements pass as 40")
	}
}
