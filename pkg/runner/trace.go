// SPDX-License-Identifier: MIT

package runner

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// traceRecorder keeps the OCPP-J frames of one story in wire order, for
// every station the story uses. It is safe for concurrent use.
type traceRecorder struct {
	mu     sync.Mutex
	hide   redactor
	frames [][]byte
}

// record appends a copy of one frame as JSON text, without passwords.
func (t *traceRecorder) record(text []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.frames = append(t.frames, t.hide.text(text))
}

// trace returns the frames recorded so far.
func (t *traceRecorder) trace() *Trace {
	t.mu.Lock()
	defer t.mu.Unlock()

	return &Trace{Frames: slices.Clone(t.frames)}
}

// recordFrame records frame as JSON text. A frame that does not encode
// is left out; the station itself reports that error.
func (t *traceRecorder) recordFrame(frame []any) {
	text, err := json.Marshal(frame)
	if err == nil {
		t.record(text)
	}
}

// tracedStation records every frame that a story sends or reads on a
// station, then hands the call to the station. Close and IsOpen pass
// through unchanged.
type tracedStation struct {
	api.Station

	trace *traceRecorder
}

// Send sends frame and records it once the station accepted it.
func (s tracedStation) Send(ctx context.Context, frame []any) error {
	err := s.Station.Send(ctx, frame)
	if err == nil {
		s.trace.recordFrame(frame)
	}

	return err //nolint:wrapcheck // the wrapper must return the station's error unchanged
}

// SendText sends data unchanged and records it once the station
// accepted it.
func (s tracedStation) SendText(ctx context.Context, data []byte) error {
	err := s.Station.SendText(ctx, data)
	if err == nil {
		s.trace.record(data)
	}

	return err //nolint:wrapcheck // the wrapper must return the station's error unchanged
}

// Expect reads the next frame and records it.
func (s tracedStation) Expect(ctx context.Context) ([]any, error) {
	frame, err := s.Station.Expect(ctx)
	if err == nil {
		s.trace.recordFrame(frame)
	}

	return frame, err //nolint:wrapcheck // the wrapper must return the station's error unchanged
}

// ExpectText reads the next frame as JSON text and records it unchanged.
func (s tracedStation) ExpectText(ctx context.Context) ([]byte, error) {
	data, err := s.Station.ExpectText(ctx)
	if err == nil {
		s.trace.record(data)
	}

	return data, err //nolint:wrapcheck // the wrapper must return the station's error unchanged
}
