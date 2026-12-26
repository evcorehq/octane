// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package ast_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/story/ast"
)

func TestNames(t *testing.T) {
	t.Parallel()

	for kind, want := range map[ast.StepKind]string{
		0: "Unknown", ast.StepGiven: "Given", ast.StepWhen: "When", ast.StepThen: "Then",
		ast.StepAnd: "And", ast.StepBut: "But", ast.StepAction: "Action",
	} {
		if got := kind.String(); got != want {
			t.Errorf("StepKind(%d) = %q, want %q", int(kind), got, want)
		}
	}

	for scope, want := range map[ast.Scope]string{
		0: "unknown", ast.ScopePerStation: "per-station", ast.ScopePerRun: "per-run", ast.ScopeGlobal: "global",
	} {
		if got := scope.String(); got != want {
			t.Errorf("Scope(%d) = %q, want %q", int(scope), got, want)
		}
	}
}
