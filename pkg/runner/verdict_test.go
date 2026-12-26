// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package runner

import (
	"crypto/tls"
	"fmt"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// Each story belongs to exactly one shard, so a sharded run leaves out no story
// and runs none twice.
func TestApplyShardFilter(t *testing.T) {
	t.Parallel()

	stories := make([]*ast.Story, 100)
	for index := range stories {
		stories[index] = &ast.Story{Meta: ast.Meta{ID: fmt.Sprintf("story_%d", index)}}
	}

	for _, total := range []int{0, 1, 2, 3, 7} {
		seen := map[string]int{}

		for shard := range max(total, 1) {
			part := applyShardFilter(stories, shard, total)
			if len(part) == 0 {
				t.Errorf("shard %d of %d has no story", shard, total)
			}

			for _, one := range part {
				seen[one.Meta.ID]++
			}
		}

		for _, one := range stories {
			if seen[one.Meta.ID] != 1 {
				t.Errorf("%d shards: %s is in %d of them, want 1", total, one.Meta.ID, seen[one.Meta.ID])
			}
		}
	}
}

// The shard of a story is part of the contract (ADR 0019): it must not change
// between two versions, or a run in shards of both would leave out stories.
func TestApplyShardFilter_fixedShard(t *testing.T) {
	t.Parallel()

	for id, shard := range map[string]int{"boot": 1, "heartbeat": 1, "authorize": 2} {
		stories := []*ast.Story{{Meta: ast.Meta{ID: id}}}

		if len(applyShardFilter(stories, shard, 4)) != 1 {
			t.Errorf("%s is not in shard %d of 4", id, shard)
		}
	}
}

func TestInSection(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		word, spec string
		want       bool
	}{
		{"5.1", "5.1", true},
		{"5.1.2", "5.1", true},
		{"5.13", "5.1", false},
		{"5.1", "5.13", false},
		{"k01", "k", true},
		{"k09", "k", true},
		{"key", "k", false},
		{"k01.fr.02", "k01", true},
		{"k011", "k01", false},
		{"a01", "k", false},
	} {
		if got := inSection(tc.word, tc.spec); got != tc.want {
			t.Errorf("inSection(%q, %q) = %v, want %v", tc.word, tc.spec, got, tc.want)
		}
	}
}

// A result from the cache counts only for the same way to reach the CSMS.
func TestEndpointSHA(t *testing.T) {
	t.Parallel()

	one, two := &tls.Certificate{Certificate: [][]byte{{1}}}, &tls.Certificate{Certificate: [][]byte{{2}}}
	seen := map[string]int{}

	for index, cfg := range []Config{
		{},
		{CSMSEndpoint: "ws://a"},
		{InsecureSkipVerify: true},
		{Security: api.Security{BasicAuthURL: "ws://a"}},
		{Security: api.Security{TLSURL: "ws://a"}},
		{Security: api.Security{StationCertificate: one}},
		{Security: api.Security{StationCertificate: two}},
		{Security: api.Security{ExpiredCertificate: one}},
		{Security: api.Security{StationCertificate: one, ExpiredCertificate: two}},
	} {
		sum, err := endpointSHA(cfg)
		if err != nil {
			t.Fatal(err)
		}

		if other, found := seen[sum]; found {
			t.Errorf("configurations %d and %d have the same hash", other, index)
		}

		seen[sum] = index
	}
}

func TestCacheScope(t *testing.T) {
	t.Parallel()

	for scope, want := range map[ast.Scope]string{
		ast.ScopePerStation: "CP01", ast.ScopePerRun: "run-1", ast.ScopeGlobal: "",
	} {
		node := storyNode{
			story:    &ast.Story{Meta: ast.Meta{Depends: []ast.Dependency{{ID: "a", Scope: scope}}}},
			scopeKey: "CP01",
		}

		if got := cacheScope(node, "run-1"); got != want {
			t.Errorf("cacheScope(%s) = %q, want %q", scope, got, want)
		}
	}
}
