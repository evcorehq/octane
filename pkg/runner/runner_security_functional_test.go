// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

const (
	patternSecurityFixture = "a mock station sends and logs its passwords"
	securityPassword       = "00112233445566778899aabbccddeeff"
)

// registerSecurityFixture registers a keyword that puts both passwords of
// the run on the wire and in the log.
func registerSecurityFixture() {
	registry.Register(api.Keyword{
		Pattern: patternSecurityFixture,
		Layer:   api.LayerPrimitive,
		Func: func(ctx context.Context, state api.State, _ api.Args) error {
			state.RegisterStation("CP01", mock.NewMockStation())

			value, err := state.Station("CP01")
			if err != nil {
				return err //nolint:wrapcheck // test fixture
			}

			security := state.Security()
			state.Logf("passwords %s and %s", security.StationPassword, security.NextPassword())

			return value.SendText( //nolint:wrapcheck // test fixture
				ctx,
				fmt.Appendf(nil, `[2,"1","X",{"a":%q,"b":%q}]`, security.StationPassword, security.NextPassword()),
			)
		},
	})
}

const storySecurity = `Meta
    Name:      Passwords in a story
    Id:        passwords
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Send the passwords
    When  a mock station sends and logs its passwords
`

// TestRun_HidesPasswords checks that no password reaches the story result,
// which feeds every report and the cache (ADR 0027).
func TestRun_HidesPasswords(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/passwords.story", storySecurity)

	cfg := noopCfg(storyDir)
	cfg.Security = api.Security{StationPassword: securityPassword}

	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	story := storyResultsByTestID(result.Stories)["passwords"]
	if story.Status != runner.StatusPassed || len(story.Trace.Frames) != 1 {
		t.Fatalf("story = %+v, want one frame and passed", story)
	}

	text := string(story.Trace.Frames[0])
	if text != `[2,"1","X",{"a":"***","b":"***"}]` {
		t.Errorf("trace = %s, want both passwords hidden", text)
	}

	for _, finding := range story.Findings {
		text += finding.Message
	}

	if !strings.Contains(text, "passwords *** and ***") || strings.Contains(text, securityPassword) {
		t.Errorf("findings show a password: %s", text)
	}
}
