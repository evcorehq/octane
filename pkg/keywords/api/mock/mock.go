// SPDX-License-Identifier: MIT

// Package mock provides in-memory test doubles for the [api.State] and
// [api.Station] interfaces defined in pkg/keywords/api.
//
// Keyword authors use this package to unit-test their keyword functions
// without importing pkg/runner/, pkg/transport/, or any network library.
// The package depends only on the standard library, the api package that it
// doubles and the clock of pkg/engine.
//
// Typical usage:
//
//	state := mock.NewMockState()
//	station := mock.NewMockStation()
//	state.RegisterStation("CP01", station)
//	station.QueueFrame([]any{3, "msg-01", "BootNotificationResponse",
//	    map[string]any{"currentTime": "2024-01-01T00:00:00Z",
//	        "interval": 300, "status": "Accepted"}})
//
//	err := myKeyword(context.Background(), state, args)
//	// assert err, station.SentFrames(), state.Logs(), …
package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/evcorehq/octane/pkg/engine/clock"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

// State is an in-memory implementation of [api.State] for use in keyword
// unit tests. It holds a map of named mock stations, a configurable
// frozen clock, and an append-only log buffer.
//
// The zero value is not usable; create instances via [NewMockState].
type State struct {
	// stations holds the registered mock stations keyed by handle name.
	stations map[string]api.Station

	// frozenTime is the fixed time returned by [State.Now].
	frozenTime time.Time

	// clk is the clock used by [State.Sleep]. Defaults to a
	// [clock.DeterministicClock] frozen at the zero time. Inject a
	// custom clock via [State.SetClock] to control sleep behaviour in
	// timing-sensitive tests.
	clk clock.Clock

	// logs accumulates every Logf call for later assertion.
	logs []string

	// scratch is the per-scenario key-value stash used by Stash/Pop.
	scratch map[string]any

	// csmsBaseURL is the mock CSMS base URL returned by [State.CSMSBaseURL].
	// Set it via [State.SetCSMSBaseURL].
	csmsBaseURL string

	// control is the controller returned by [State.Control].
	control api.Controller

	// security is returned by [State.Security].
	security api.Security

	// runValues is returned by [State.RunValue].
	runValues map[string]json.RawMessage

	// fleet is returned by [State.Fleet].
	fleet api.FleetServer
}

// NewMockState returns a ready-to-use *[State] with an empty station map,
// a zero-value frozen time, a deterministic clock frozen at the zero
// time, and an empty log buffer.
//
// The frozen time defaults to the zero value of [time.Time]. Call
// [State.SetNow] to configure a specific instant before the test runs
// the keyword under test.
//
// The default clock is a [clock.DeterministicClock] that never advances
// on its own. Call [State.SetClock] to inject a custom clock when the
// keyword under test calls [State.Sleep].
func NewMockState() *State {
	return &State{
		stations:   make(map[string]api.Station),
		frozenTime: time.Time{},
		clk:        clock.Deterministic(time.Time{}),
		logs:       nil,
		scratch:    make(map[string]any),
	}
}

// Station returns the [api.StationValue] registered under the given handle.
// It panics if no station has been registered for that name, because
// an unresolved station handle is a test-setup bug, not a runtime error.
//
// Call [State.RegisterStation] before running the keyword under test.
func (s *State) Station(handle string) (api.StationValue, error) {
	station, found := s.stations[handle]
	if !found {
		panic(fmt.Sprintf(
			"mock.State: station %q not registered; "+
				"call RegisterStation before running the keyword",
			handle,
		))
	}

	return api.StationValue{Station: station}, nil
}

// Now returns the frozen time configured via [State.SetNow]. The default
// value is the zero value of [time.Time]. Keywords must call
// [api.State.Now] instead of [time.Now] to remain deterministic
// (constitution principle IV).
func (s *State) Now() time.Time {
	return s.frozenTime
}

// Logf appends a formatted message to the internal log buffer. The format
// string and arguments follow [fmt.Sprintf] conventions. Retrieve the
// accumulated messages with [State.Logs].
func (s *State) Logf(format string, args ...any) {
	s.logs = append(s.logs, fmt.Sprintf(format, args...))
}

// SetNow sets the frozen time returned by [State.Now]. Call this before
// running the keyword under test to control timestamp behaviour.
func (s *State) SetNow(frozenTime time.Time) {
	s.frozenTime = frozenTime
}

// SetClock replaces the clock used by [State.Sleep]. Use this in tests
// that exercise keywords which call [api.State.Sleep] — typically timing
// primitives such as "wait {duration:duration}" — to inject a
// [clock.DeterministicClock] that can be advanced without real wall-clock
// delay.
//
// If not called, [State.Sleep] delegates to the default deterministic
// clock frozen at the zero time (see [NewMockState]), so a Sleep of more than
// zero waits until its context ends.
func (s *State) SetClock(clk clock.Clock) {
	s.clk = clk
}

// Sleep delegates to the injected clock's Sleep method. It blocks until
// d has elapsed on the clock, or until ctx is cancelled. Use
// [State.SetClock] to inject a [clock.DeterministicClock] in tests that
// must advance time without real wall-clock delay.
func (s *State) Sleep(ctx context.Context, d time.Duration) error {
	err := s.clk.Sleep(ctx, d)
	if err != nil {
		return fmt.Errorf("mock: clock sleep: %w", err)
	}

	return nil
}

// RegisterStation adds station under handle so that [State.Station] can
// return it. Registering the same handle twice replaces the previous entry
// without panicking, which simplifies test-table setups that reuse the same
// handle name across rows.
func (s *State) RegisterStation(handle string, station api.Station) {
	s.stations[handle] = station
}

// Stash stores value under key in the scenario scratch space.
// Values are retrievable via [State.Pop] until consumed.
func (s *State) Stash(key string, value any) {
	s.scratch[key] = value
}

// Pop retrieves and removes the value stored under key.
// Returns the value and true if the key exists; otherwise nil and false.
func (s *State) Pop(key string) (any, bool) {
	val, ok := s.scratch[key]
	if ok {
		delete(s.scratch, key)
	}

	return val, ok
}

// CSMSBaseURL implements [api.State]. It returns the base WebSocket URL
// configured via [State.SetCSMSBaseURL]. Returns an empty string when
// not set, which causes lifecycle keywords to return a descriptive error.
func (s *State) CSMSBaseURL() string {
	return s.csmsBaseURL
}

// StationID implements [api.State]. It returns the handle.
func (s *State) StationID(handle string) string {
	return s.Security().Identity(handle)
}

// SetCSMSBaseURL sets the CSMS base URL returned by [State.CSMSBaseURL].
// Call this in tests that exercise lifecycle keywords so they can resolve
// the per-station WebSocket URL without a real runner config.
func (s *State) SetCSMSBaseURL(url string) {
	s.csmsBaseURL = url
}

// Control implements [api.State]. It returns the controller set with
// [State.SetControl], or nil when none is set.
func (s *State) Control() api.Controller {
	return s.control
}

// SetControl sets the controller returned by [State.Control]. Use it with
// [Controller] to test keywords that stand for operator steps.
func (s *State) SetControl(control api.Controller) {
	s.control = control
}

// Fleet implements [api.State]. It returns the server set with
// [State.SetFleet], or nil when none is set.
func (s *State) Fleet() api.FleetServer {
	return s.fleet
}

// SetFleet sets the server returned by [State.Fleet].
func (s *State) SetFleet(fleet api.FleetServer) {
	s.fleet = fleet
}

// Security implements [api.State]. It returns the settings set with
// [State.SetSecurity], or the zero value.
func (s *State) Security() api.Security {
	return s.security
}

// SetSecurity sets the settings returned by [State.Security].
func (s *State) SetSecurity(security api.Security) {
	s.security = security
}

// RunValue implements [api.State]. It returns a value set with
// [State.SetRunValue].
func (s *State) RunValue(name string) (json.RawMessage, bool) {
	value, ok := s.runValues[name]

	return value, ok
}

// SetRunValue sets a value returned by [State.RunValue].
func (s *State) SetRunValue(name string, value json.RawMessage) {
	if s.runValues == nil {
		s.runValues = map[string]json.RawMessage{}
	}

	s.runValues[name] = value
}

// Logs returns a copy of all messages passed to [State.Logf] in the order
// they were emitted. The returned slice is a snapshot; subsequent Logf
// calls do not affect it.
func (s *State) Logs() []string {
	result := make([]string, len(s.logs))

	copy(result, s.logs)

	return result
}

// Station is an in-memory implementation of [api.Station] for use in
// keyword unit tests. It records every frame passed to [Station.Send] or
// [Station.SendText] and serves pre-queued frames from [Station.Expect]
// and [Station.ExpectText].
//
// Note: this type is named Station and lives in the mock package; it
// implements the [api.Station] interface but is distinct from it. When
// both appear in the same file, qualify the interface as [api.Station]
// and this concrete type as [mock.Station] to avoid confusion.
//
// The zero value is not usable; create instances via [NewMockStation]. A Station
// is safe for concurrent use.
type Station struct {
	// mu guards the fields below.
	mu sync.Mutex

	// arrived is closed when the next frame is queued.
	arrived chan struct{}

	// sentFrames accumulates every frame passed to Send.
	sentFrames [][]any

	// pendingFrames is the FIFO queue consumed by Expect.
	pendingFrames [][]any

	// sendErr is returned by Send when non-nil.
	sendErr error

	// expectErr is returned by Expect when non-nil (takes priority over
	// pendingFrames).
	expectErr error

	// open tracks the connection state. True means the station is open.
	open bool
}

// NewMockStation returns a ready-to-use *[Station] with empty frame
// buffers, nil errors, and the connection open (IsOpen returns true
// until [Station.Close] is called).
func NewMockStation() *Station {
	return &Station{
		mu:            sync.Mutex{},
		arrived:       make(chan struct{}),
		sentFrames:    nil,
		pendingFrames: nil,
		sendErr:       nil,
		expectErr:     nil,
		open:          true,
	}
}

// Send records frame in the internal sent-frames buffer and returns the
// configured send error (nil by default). The context is checked for
// cancellation before appending; if ctx.Err() is non-nil, Send returns
// that error immediately without recording the frame.
//
// Use [Station.SentFrames] after the keyword returns to assert the
// sequence and content of outbound frames.
func (st *Station) Send(ctx context.Context, frame []any) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("mock: send context: %w", err)
	}

	st.mu.Lock()
	defer st.mu.Unlock()

	if st.sendErr != nil {
		return st.sendErr
	}

	clone := make([]any, len(frame))

	copy(clone, frame)

	st.sentFrames = append(st.sentFrames, clone)

	return nil
}

// SendText decodes data, one frame as JSON text, and records it like
// [Station.Send], so [Station.SentFrames] returns frames sent either way.
// It returns an error if data is not a JSON array.
func (st *Station) SendText(ctx context.Context, data []byte) error {
	var frame []any

	err := json.Unmarshal(data, &frame)
	if err != nil {
		return fmt.Errorf("mock: send text: %w", err)
	}

	return st.Send(ctx, frame)
}

// ExpectText is [Station.Expect], but it returns the next frame encoded as
// JSON text, as a real station returns the text it read from the wire.
func (st *Station) ExpectText(ctx context.Context) ([]byte, error) {
	frame, err := st.Expect(ctx)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(frame)
	if err != nil {
		return nil, fmt.Errorf("mock: expect text: %w", err)
	}

	return data, nil
}

// Expect dequeues and returns the next frame from the pre-queued buffer.
// If a non-nil expect error has been configured via [Station.SetExpectError],
// it is returned immediately without consuming the queue. If the queue is
// empty and no error is configured, Expect blocks until a frame is queued, or
// until the context expires and then returns ctx.Err().
func (st *Station) Expect(ctx context.Context) ([]any, error) {
	for {
		frame, arrived, err := st.dequeue()
		if frame != nil || err != nil {
			return frame, err
		}

		select {
		case <-arrived:
		case <-ctx.Done():
			return nil, fmt.Errorf("mock: expect context: %w", ctx.Err())
		}
	}
}

// dequeue returns the next frame, or a channel that is closed when one comes.
func (st *Station) dequeue() ([]any, <-chan struct{}, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.expectErr != nil {
		return nil, nil, st.expectErr
	}

	if len(st.pendingFrames) == 0 {
		return nil, st.arrived, nil
	}

	frame := st.pendingFrames[0]
	st.pendingFrames = st.pendingFrames[1:]

	return frame, nil, nil
}

// SentFrames returns a copy of every frame recorded by [Station.Send] in
// the order they were sent. The returned slice is a snapshot; subsequent
// Send calls do not affect it.
func (st *Station) SentFrames() [][]any {
	st.mu.Lock()
	defer st.mu.Unlock()

	result := make([][]any, len(st.sentFrames))

	for idx, frame := range st.sentFrames {
		clone := make([]any, len(frame))

		copy(clone, frame)

		result[idx] = clone
	}

	return result
}

// QueueFrame appends frame to the back of the pending-frames FIFO queue.
// Each [Station.Expect] call dequeues from the front, so frames are
// delivered in the order they were queued.
func (st *Station) QueueFrame(frame []any) {
	clone := make([]any, len(frame))

	copy(clone, frame)

	st.mu.Lock()
	defer st.mu.Unlock()

	st.pendingFrames = append(st.pendingFrames, clone)

	close(st.arrived)
	st.arrived = make(chan struct{})
}

// SetSendError configures the error that [Station.Send] returns on every
// subsequent call. Pass nil to clear a previously set error.
func (st *Station) SetSendError(err error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.sendErr = err
}

// SetExpectError configures the error that [Station.Expect] returns on
// every subsequent call, regardless of the pending-frames queue.
// Pass nil to clear a previously set error.
func (st *Station) SetExpectError(err error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.expectErr = err
}

// Close marks the station as closed. Subsequent calls to [Station.IsOpen]
// return false. Close is idempotent and always returns nil.
func (st *Station) Close() error {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.open = false

	return nil
}

// IsOpen reports whether the station has not yet been closed.
// It returns true from construction until [Station.Close] is called.
func (st *Station) IsOpen() bool {
	st.mu.Lock()
	defer st.mu.Unlock()

	return st.open
}
