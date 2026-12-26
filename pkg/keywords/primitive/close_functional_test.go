// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package primitive_test exercises the close primitive keyword
// against mock.MockState and mock.MockStation.
// The close keyword's Func calls Close() on the station registered
// under the given handle; a second IsOpen() call must return false.
package primitive_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	// handleClose is the station handle name used across close tests.
	handleClose = "CP02"

	// patternClose is the step text for the close keyword.
	patternClose = "close station {station:string}"
)

// Test_primitive_closeStation verifies that calling the close keyword's Func
// invokes Close() on the mock station so that IsOpen() returns false.
func Test_primitive_closeStation(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	station := mock.NewMockStation()
	state.RegisterStation(handleClose, station)

	keywordFunc := resolveFunc(t, patternClose)

	args := api.NewArgs(map[string]any{
		"station": handleClose,
	})

	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf("close keyword Func: unexpected error: %v", err)
	}

	// Invariant: the station must be closed after the keyword executes.
	if station.IsOpen() {
		t.Errorf(
			"Station(%q).IsOpen() after close: want false, got true",
			handleClose,
		)
	}
}

// Test_primitive_closeStation_CloseError verifies that closing a station
// whose underlying mock.Station returns an error from Close() propagates
// that error from the keyword's Func.
func Test_primitive_closeStation_CloseError(t *testing.T) {
	t.Parallel()

	// closeErrorStation wraps mock.Station but makes Close() return an error.
	// This exercises the error-propagation branch in closeStation.
	state := mock.NewMockState()
	station := &closeErrorStation{inner: mock.NewMockStation()}
	state.RegisterStation(handleClose, station)

	keywordFunc := resolveFunc(t, patternClose)

	args := api.NewArgs(map[string]any{
		"station": handleClose,
	})

	err := keywordFunc(context.Background(), state, args)

	// Invariant: a Close() error must be surfaced by the keyword.
	if err == nil {
		t.Fatal(
			"close keyword Func: want error when Close() fails, got nil",
		)
	}

	if !errors.Is(err, errCloseStub) {
		t.Errorf(
			"close keyword Func: want errors.Is(err, errCloseStub), got %v",
			err,
		)
	}
}

// Test_primitive_closeStation_LogsCloseMessage verifies that the close keyword
// emits a log message that includes the handle name after closing.
func Test_primitive_closeStation_LogsCloseMessage(t *testing.T) {
	t.Parallel()

	state := mock.NewMockState()
	station := mock.NewMockStation()
	state.RegisterStation(handleClose, station)

	keywordFunc := resolveFunc(t, patternClose)

	args := api.NewArgs(map[string]any{
		"station": handleClose,
	})

	err := keywordFunc(context.Background(), state, args)
	if err != nil {
		t.Fatalf("close keyword Func: unexpected error: %v", err)
	}

	logs := state.Logs()

	// Invariant: at least one log line must mention the handle name.
	found := false

	for _, line := range logs {
		if strings.Contains(line, handleClose) {
			found = true

			break
		}
	}

	if !found {
		t.Errorf(
			"close keyword Func: no log line mentioning handle %q; logs: %v",
			handleClose,
			logs,
		)
	}
}

// errCloseStub is the sentinel error returned by closeErrorStation.Close().
var errCloseStub = errors.New("stub: Close failed")

// closeErrorStation is a minimal api.Station wrapper whose Close() always
// returns errCloseStub. All other methods delegate to a real mock.Station.
type closeErrorStation struct {
	inner *mock.Station
}

func (s *closeErrorStation) Send(ctx context.Context, frame []any) error {
	err := s.inner.Send(ctx, frame)
	if err != nil {
		return fmt.Errorf("test: send: %w", err)
	}

	return nil
}

func (s *closeErrorStation) Expect(ctx context.Context) ([]any, error) {
	frame, err := s.inner.Expect(ctx)
	if err != nil {
		return nil, fmt.Errorf("test: expect: %w", err)
	}

	return frame, nil
}

func (s *closeErrorStation) SendText(ctx context.Context, data []byte) error {
	err := s.inner.SendText(ctx, data)
	if err != nil {
		return fmt.Errorf("test: send text: %w", err)
	}

	return nil
}

func (s *closeErrorStation) ExpectText(ctx context.Context) ([]byte, error) {
	data, err := s.inner.ExpectText(ctx)
	if err != nil {
		return nil, fmt.Errorf("test: expect text: %w", err)
	}

	return data, nil
}

func (*closeErrorStation) Close() error {
	return errCloseStub
}

func (s *closeErrorStation) IsOpen() bool {
	return s.inner.IsOpen()
}
