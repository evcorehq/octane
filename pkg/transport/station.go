// SPDX-License-Identifier: MIT

package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

// Handle is the concrete Station returned by Dial. It wraps a single
// *websocket.Conn and provides Send, Expect, and Close.
//
// The reader goroutine is started by newStationHandle and runs until the
// connection is closed or an unrecoverable read error occurs. All decoded
// frames are queued on inbound for consumption by Expect.
//
// The reader goroutine's context is derived from the caller's context;
// closing the WebSocket connection causes conn.Read to return an error,
// which terminates the goroutine and triggers the deferred cancel.
type Handle struct {
	conn     *websocket.Conn
	inbound  chan inboundFrame
	closed   chan struct{}
	once     sync.Once
	readErr  atomic.Pointer[error]
	maxBytes int64
}

// inboundFrame is one frame read from the WebSocket: the decoded JSON
// array and the exact text it was decoded from.
type inboundFrame struct {
	frame []any
	text  []byte
}

// newStationHandle allocates a Handle, starts the reader goroutine,
// and returns the concrete *Handle pointer.
//
// The caller is responsible for calling conn.SetReadLimit before invoking
// newStationHandle. Closing the connection (via Close) causes the next
// conn.Read to return an error, which terminates the goroutine.
func newStationHandle(
	ctx context.Context,
	conn *websocket.Conn,
	maxBytes int64,
) *Handle {
	readerCtx, cancel := context.WithCancel(ctx)

	handle := &Handle{
		conn:     conn,
		inbound:  make(chan inboundFrame, inboundBufSize),
		closed:   make(chan struct{}),
		once:     sync.Once{},
		readErr:  atomic.Pointer[error]{},
		maxBytes: maxBytes,
	}

	go func() {
		defer cancel()

		handle.readLoop(readerCtx)
	}()

	return handle
}

// Send encodes frame as a JSON array and writes it to the WebSocket.
//
// On a write failure after Close, it returns [*StationClosedError].
// Send is safe for concurrent use.
func (sta *Handle) Send(
	ctx context.Context,
	frame []any,
) error {
	data, err := json.Marshal(frame)
	if err != nil {
		return fmt.Errorf("transport: marshal frame: %w", err)
	}

	return sta.SendText(ctx, data)
}

// SendText writes data, one OCPP-J message as JSON text, to the WebSocket
// as a text frame, unchanged. It does not check data: the caller builds it,
// for example with the constructors of the ocpp16j module (ADR 0025).
//
// On a write failure after Close, it returns [*StationClosedError].
// SendText is safe for concurrent use.
func (sta *Handle) SendText(ctx context.Context, data []byte) error {
	err := sta.conn.Write(ctx, websocket.MessageText, data)
	if err != nil {
		select {
		case <-sta.closed:
			return &StationClosedError{}
		default:
			return fmt.Errorf("transport: write frame: %w", err)
		}
	}

	return nil
}

// Expect blocks until an inbound OCPP-J frame is available, the context is
// cancelled, or the station is closed.
//
// Frames already buffered in the inbound queue are delivered even after
// Close is called — the channel is drained before StationClosedError is
// returned. If the connection was closed due to an oversized frame,
// [*FrameTooLargeError] is returned after the buffer is exhausted.
func (sta *Handle) Expect(ctx context.Context) ([]any, error) {
	next, err := sta.next(ctx)
	if err != nil {
		return nil, err
	}

	return next.frame, nil
}

// ExpectText is Expect, but it returns the exact JSON text of the frame as
// it was read from the WebSocket, so the caller can parse it itself, for
// example with ocpp16j.Parse (ADR 0025). Expect and ExpectText read from
// the same queue: each frame is returned once, by one of them.
func (sta *Handle) ExpectText(ctx context.Context) ([]byte, error) {
	next, err := sta.next(ctx)
	if err != nil {
		return nil, err
	}

	return next.text, nil
}

// next blocks until an inbound frame is available, the context is
// cancelled, or the station is closed.
func (sta *Handle) next(ctx context.Context) (inboundFrame, error) {
	select {
	case next, ok := <-sta.inbound:
		if !ok {
			return inboundFrame{}, sta.closeError()
		}

		return next, nil

	case <-ctx.Done():
		return inboundFrame{}, fmt.Errorf("transport: expect context: %w", ctx.Err())

	case <-sta.closed:
		return sta.drainOnClose()
	}
}

// Close gracefully closes the WebSocket connection with status 1000 (normal
// closure). Subsequent calls to Close are no-ops and return nil. Close is
// safe for concurrent use.
func (sta *Handle) Close() error {
	sta.once.Do(func() {
		close(sta.closed)
		_ = sta.conn.Close(websocket.StatusNormalClosure, "")
	})

	return nil
}

// IsOpen reports whether the connection is currently open. It returns
// false once [Close] has been called. IsOpen is safe for concurrent use.
func (sta *Handle) IsOpen() bool {
	select {
	case <-sta.closed:
		return false
	default:
		return true
	}
}

// drainOnClose attempts to return one buffered inbound frame after the
// station has been closed, giving keyword authors a chance to collect the
// final server response before the closed error is propagated.
func (sta *Handle) drainOnClose() (inboundFrame, error) {
	select {
	case next, ok := <-sta.inbound:
		if ok {
			return next, nil
		}

		return inboundFrame{}, sta.closeError()
	default:
	}

	return inboundFrame{}, &StationClosedError{}
}

// closeError returns the appropriate error for when the inbound channel closes.
// If the reader goroutine recorded a frame-size error it is returned as
// *FrameTooLargeError; otherwise *StationClosedError is returned.
func (sta *Handle) closeError() error {
	if errPtr := sta.readErr.Load(); errPtr != nil {
		return *errPtr
	}

	return &StationClosedError{}
}

// readLoop is the reader goroutine started by newStationHandle. It reads
// frames from the WebSocket, decodes each as a JSON array, and sends the
// result to the inbound channel.
//
// When a frame is over the read limit (websocket.ErrMessageTooBig, or a
// close with StatusMessageTooBig 1009), an *FrameTooLargeError is
// stored in readErr so that Expect can surface it to callers after the buffer
// is drained. All other read errors terminate the loop silently (the
// connection is already closed at that point).
func (sta *Handle) readLoop(ctx context.Context) {
	defer close(sta.inbound)

	for {
		if done := sta.readOneFrame(ctx); done {
			return
		}
	}
}

// readOneFrame reads a single frame from the WebSocket and forwards it to
// the inbound channel. It returns true when the loop should terminate.
func (sta *Handle) readOneFrame(ctx context.Context) bool {
	msgType, data, err := sta.conn.Read(ctx)
	if err != nil {
		sta.storeReadError(err)

		return true
	}

	if msgType != websocket.MessageText {
		return false
	}

	var frame []any

	err = json.Unmarshal(data, &frame)
	if err != nil {
		// Non-JSON frames are silently dropped; they are not valid
		// OCPP-J and will surface as a missing Expect delivery to
		// the test scenario.
		return false
	}

	select {
	case sta.inbound <- inboundFrame{frame: frame, text: data}:
	case <-sta.closed:
		return true
	}

	return false
}

// storeReadError records a *FrameTooLargeError when an inbound frame is
// over the read limit: the library returns an error that wraps
// websocket.ErrMessageTooBig and closes the connection with
// StatusMessageTooBig (1009), or the peer closes with that status. All
// other errors are silently discarded because the connection is already
// closed at that point.
func (sta *Handle) storeReadError(err error) {
	if !errors.Is(err, websocket.ErrMessageTooBig) &&
		websocket.CloseStatus(err) != websocket.StatusMessageTooBig {
		return
	}

	frameErr := error(&FrameTooLargeError{
		Limit:  sta.maxBytes,
		Actual: -1,
	})
	sta.readErr.Store(&frameErr)
}
