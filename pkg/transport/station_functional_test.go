// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package transport_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/transport"
)

const subprotocol = "ocpp1.6"

// echoHandler accepts the ocpp1.6 subprotocol and writes back every message
// it reads, with the same message type.
func echoHandler(t *testing.T) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			Subprotocols: []string{subprotocol},
		})
		if err != nil {
			return
		}

		defer func() { _ = conn.CloseNow() }()

		for {
			msgType, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}

			if err := conn.Write(r.Context(), msgType, data); err != nil {
				return
			}
		}
	}
}

// dialEcho starts an echo server and dials it with opts.
func dialEcho(t *testing.T, opts transport.DialOptions) *transport.Handle {
	t.Helper()

	srv := httptest.NewServer(echoHandler(t))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sta, err := transport.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), opts)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}

	t.Cleanup(func() { _ = sta.Close() })

	return sta
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	return ctx
}

func TestStation_SendExpectRoundTrip(t *testing.T) {
	t.Parallel()

	sta := dialEcho(t, transport.DialOptions{
		Subprotocols:     []string{subprotocol},
		HandshakeTimeout: 5 * time.Second,
		MaxFrameBytes:    4096,
	})
	ctx := testContext(t)

	if !sta.IsOpen() {
		t.Fatal("IsOpen() = false after Dial")
	}

	if err := sta.Send(ctx, []any{2, "1", "Heartbeat", map[string]any{}}); err != nil {
		t.Fatalf("Send: %v", err)
	}

	frame, err := sta.Expect(ctx)
	if err != nil {
		t.Fatalf("Expect: %v", err)
	}

	if len(frame) != 4 || frame[1] != "1" || frame[2] != "Heartbeat" {
		t.Errorf("Expect = %v, want the frame sent", frame)
	}
}

func TestStation_SendTextExpectTextKeepsTheBytes(t *testing.T) {
	t.Parallel()

	sta := dialEcho(t, transport.DialOptions{
		Subprotocols:     []string{subprotocol},
		HandshakeTimeout: 5 * time.Second,
		MaxFrameBytes:    4096,
	})
	ctx := testContext(t)

	// The spacing and the number 1.50 would change if the frame were
	// decoded and encoded again; ExpectText returns the text as read.
	text := []byte(`[2, "1", "MeterValues", {"value": 1.50}]`)

	if err := sta.SendText(ctx, text); err != nil {
		t.Fatalf("SendText: %v", err)
	}

	got, err := sta.ExpectText(ctx)
	if err != nil {
		t.Fatalf("ExpectText: %v", err)
	}

	if string(got) != string(text) {
		t.Errorf("ExpectText = %s, want %s", got, text)
	}
}

func TestStation_ReportsMessagesThatAreNoOCPPJ(t *testing.T) {
	t.Parallel()

	// The server sends a binary message and a text message that is not JSON
	// before a valid frame: each one is an error, then the frame comes. The
	// last two frames are valid JSON, but Go cannot decode their number.
	const hugeNumber = `[3,"8",{"cost":1e400}]`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			Subprotocols: []string{subprotocol},
		})
		if err != nil {
			return
		}

		defer func() { _ = conn.CloseNow() }()

		_ = conn.Write(r.Context(), websocket.MessageBinary, []byte{0x01})
		_ = conn.Write(r.Context(), websocket.MessageText, []byte("not json"))
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(`[3,"7",{}]`))
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(hugeNumber))
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(hugeNumber))
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(srv.Close)

	ctx := testContext(t)

	sta, err := transport.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"),
		transport.DialOptions{Subprotocols: []string{subprotocol}})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}

	t.Cleanup(func() { _ = sta.Close() })

	var invalid *transport.InvalidMessageError

	_, err = sta.Expect(ctx)
	if !errors.As(err, &invalid) || !invalid.Binary || string(invalid.Data) != "\x01" {
		t.Errorf("first Expect error = %v, want *InvalidMessageError for the binary message", err)
	}

	_, err = sta.ExpectText(ctx)
	if !errors.As(err, &invalid) || invalid.Binary || string(invalid.Data) != "not json" {
		t.Errorf("ExpectText error = %v, want *InvalidMessageError for the text message", err)
	}

	frame, err := sta.Expect(ctx)
	if err != nil {
		t.Fatalf("Expect: %v", err)
	}

	if len(frame) != 3 || frame[1] != "7" {
		t.Errorf("Expect = %v, want [3 7 map[]]", frame)
	}

	text, err := sta.ExpectText(ctx)
	if err != nil || string(text) != hugeNumber {
		t.Errorf("ExpectText = %s, %v; want %s", text, err, hugeNumber)
	}

	if frame, err := sta.Expect(ctx); err == nil || frame != nil {
		t.Errorf("Expect = %v, %v; want only an error", frame, err)
	}
}

func TestStation_CloseIsIdempotentAndStopsSendAndExpect(t *testing.T) {
	t.Parallel()

	sta := dialEcho(t, transport.DialOptions{Subprotocols: []string{subprotocol}})
	ctx := testContext(t)

	if err := sta.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := sta.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	if sta.IsOpen() {
		t.Error("IsOpen() = true after Close")
	}

	var closed *transport.StationClosedError

	if err := sta.Send(ctx, []any{2, "1", "Heartbeat", map[string]any{}}); !errors.As(err, &closed) {
		t.Errorf("Send after Close = %v, want *StationClosedError", err)
	}

	if _, err := sta.Expect(ctx); !errors.As(err, &closed) {
		t.Errorf("Expect after Close = %v, want *StationClosedError", err)
	}

	if err := sta.SendText(ctx, []byte(`[2,"1","Heartbeat",{}]`)); !errors.As(err, &closed) {
		t.Errorf("SendText after Close = %v, want *StationClosedError", err)
	}

	if _, err := sta.ExpectText(ctx); !errors.As(err, &closed) {
		t.Errorf("ExpectText after Close = %v, want *StationClosedError", err)
	}
}

func TestStation_ExpectHonoursContext(t *testing.T) {
	t.Parallel()

	sta := dialEcho(t, transport.DialOptions{Subprotocols: []string{subprotocol}})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := sta.Expect(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expect = %v, want context.DeadlineExceeded", err)
	}
}

func TestStation_SendRejectsUnencodableFrame(t *testing.T) {
	t.Parallel()

	sta := dialEcho(t, transport.DialOptions{Subprotocols: []string{subprotocol}})

	err := sta.Send(testContext(t), []any{make(chan int)})
	if err == nil || !strings.Contains(err.Error(), "marshal frame") {
		t.Errorf("Send = %v, want a marshal error", err)
	}
}

func TestDial_RejectsBadURLs(t *testing.T) {
	t.Parallel()

	ctx := testContext(t)

	if _, err := transport.Dial(ctx, "http://csms.example/ocpp", transport.DialOptions{}); err == nil ||
		!strings.Contains(err.Error(), "unsupported URL scheme") {
		t.Errorf("Dial(http) = %v, want an unsupported scheme error", err)
	}

	if _, err := transport.Dial(ctx, "ws://%zz", transport.DialOptions{}); err == nil ||
		!strings.Contains(err.Error(), "invalid URL") {
		t.Errorf("Dial(bad URL) = %v, want an invalid URL error", err)
	}
}

func TestDial_ConnectionRefusedHidesCredentials(t *testing.T) {
	t.Parallel()

	// A listener closed right away gives a port that refuses connections.
	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(testContext(t), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	addr := listener.Addr().String()
	_ = listener.Close()

	_, err = transport.Dial(testContext(t), "ws://user:secret@"+addr+"/ocpp",
		transport.DialOptions{HandshakeTimeout: 2 * time.Second})
	if err == nil {
		t.Fatal("Dial to a closed port succeeded")
	}

	var tlsErr *transport.TLSValidationError
	if errors.As(err, &tlsErr) {
		t.Errorf("Dial = %T, want a plain dial error", err)
	}

	if strings.Contains(err.Error(), "secret") {
		t.Errorf("error %q leaks the password", err)
	}
}

func TestDial_TrustedTLSConfig(t *testing.T) {
	t.Parallel()

	srv := httptest.NewTLSServer(echoHandler(t))
	t.Cleanup(srv.Close)

	// Trust the test server's own certificate: verification stays on.
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	ctx := testContext(t)

	sta, err := transport.Dial(ctx, "wss"+strings.TrimPrefix(srv.URL, "https"),
		transport.DialOptions{
			Subprotocols: []string{subprotocol},
			//nolint:gosec // G402: Dial raises MinVersion to TLS 1.2; the test checks that.
			TLSConfig: &tls.Config{
				RootCAs:    roots,
				MinVersion: tls.VersionTLS10,
			},
		})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}

	t.Cleanup(func() { _ = sta.Close() })

	if err := sta.Send(ctx, []any{2, "1", "Heartbeat", map[string]any{}}); err != nil {
		t.Fatalf("Send: %v", err)
	}

	if _, err := sta.Expect(ctx); err != nil {
		t.Fatalf("Expect: %v", err)
	}
}

func TestDial_TLSBelowVersion12IsRefused(t *testing.T) {
	t.Parallel()

	// A server that speaks TLS 1.1 at most fails the handshake, because Dial
	// raises the client's minimum version to TLS 1.2.
	srv := httptest.NewUnstartedServer(echoHandler(t))
	srv.TLS = &tls.Config{MaxVersion: tls.VersionTLS11} //nolint:gosec // the test needs an old server
	srv.StartTLS()
	t.Cleanup(srv.Close)

	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	_, err := transport.Dial(testContext(t), "wss"+strings.TrimPrefix(srv.URL, "https"),
		transport.DialOptions{
			Subprotocols: []string{subprotocol},
			TLSConfig:    &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS10}, //nolint:gosec // Dial raises it
		})

	var tlsErr *transport.TLSValidationError
	if !errors.As(err, &tlsErr) {
		t.Errorf("Dial = %v, want *TLSValidationError", err)
	}
}

// TestStation_ExpectFrameTooLarge checks that an inbound frame over
// MaxFrameBytes makes Expect return *FrameTooLargeError with the limit.
func TestStation_ExpectFrameTooLarge(t *testing.T) {
	t.Parallel()

	const limit = 64

	sta := dialEcho(t, transport.DialOptions{
		Subprotocols:     []string{subprotocol},
		HandshakeTimeout: 5 * time.Second,
		MaxFrameBytes:    limit,
	})
	ctx := testContext(t)

	big := []byte(`[2, "1", "DataTransfer", {"vendorId": "` + strings.Repeat("x", 2*limit) + `"}]`)
	if err := sta.SendText(ctx, big); err != nil {
		t.Fatalf("SendText: %v", err)
	}

	_, err := sta.Expect(ctx)

	var tooLarge *transport.FrameTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("Expect error = %v (%T), want *FrameTooLargeError", err, err)
	}

	if tooLarge.Limit != limit {
		t.Errorf("Limit = %d, want %d", tooLarge.Limit, limit)
	}
}

func TestStation_IsOpenAfterTheServerCloses(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{subprotocol}})
		if err != nil {
			return
		}

		_ = conn.Close(websocket.StatusGoingAway, "")
	}))
	t.Cleanup(srv.Close)

	ctx := testContext(t)

	sta, err := transport.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), transport.DialOptions{
		Subprotocols: []string{subprotocol},
	})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}

	t.Cleanup(func() { _ = sta.Close() })

	if _, err := sta.Expect(ctx); err == nil {
		t.Fatal("Expect returned a frame, want the end of the connection")
	}

	if sta.IsOpen() {
		t.Error("IsOpen() = true after the server closed the connection")
	}
}
