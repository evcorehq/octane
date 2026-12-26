// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package serialize_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/internal/serialize"
)

func TestSerialize(t *testing.T) {
	t.Parallel()

	const want = `{"path":"a.story","meta":{"name":"A","id":"a","tags":null,"stations":0,"timeout":0,` +
		`"parameters":null,"depends":null,"position":{"line":0,"column":0}},"background":null,"setup":null,` +
		`"scenarios":null,"teardown":null,"position":{"line":0,"column":0}}`

	got, err := serialize.Serialize(&ast.Story{Path: "a.story", Meta: ast.Meta{Name: "A", ID: "a"}})
	if err != nil || string(got) != want {
		t.Errorf("Serialize = %s, %v; want %s", got, err, want)
	}
}
