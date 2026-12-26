// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/control"
)

const (
	// quietTime is how long a station may be silent before the CSMS hangs up.
	// It keeps a story that waits for the CSMS from using its whole timeout.
	quietTime = 5 * time.Second

	// commandDelay is the time between a command of the operator and the end of
	// the connection.
	commandDelay = 20 * time.Millisecond

	frameCall     = "2"
	elementsCall  = 4
	indexType     = 0
	indexUniqueID = 1
	indexAction   = 2

	actionBoot      = "BootNotification"
	actionHeartbeat = "Heartbeat"
)

// call is a CALL that the CSMS got from a station.
type call struct {
	station string
	// uniqueID is the message id as JSON text, its quotes included.
	uniqueID string
	action   string
}

// message is one WebSocket message of the CSMS.
type message struct {
	kind websocket.MessageType
	text string
}

// answers returns what the CSMS sends for one CALL. Without a message the CSMS
// stays silent.
type answers func(call) []message

// wrongCSMS is a CSMS that accepts each connection and answers each CALL as its
// answers say. Its control adapter accepts each operator step and does nothing,
// except that a command to a station ends the connection of that station.
type wrongCSMS struct {
	answer answers

	mu    sync.Mutex
	conns map[string]map[*websocket.Conn]struct{}
}

// startCSMS starts a CSMS and its control adapter. It returns the WebSocket
// address and a client of the adapter.
func startCSMS(t *testing.T, answer answers) (string, *control.Client) {
	t.Helper()

	csms := &wrongCSMS{answer: answer, conns: map[string]map[*websocket.Conn]struct{}{}}

	stations := httptest.NewServer(http.HandlerFunc(csms.serveStation))
	t.Cleanup(stations.Close)

	adapter := httptest.NewServer(http.HandlerFunc(csms.serveOperator))
	t.Cleanup(adapter.Close)

	client, err := control.New(adapter.URL, "", nil)
	if err != nil {
		t.Fatalf("control client: %v", err)
	}

	return "ws" + strings.TrimPrefix(stations.URL, "http"), client
}

// serveOperator accepts every operation of the control contract (ADR 0021).
func (c *wrongCSMS) serveOperator(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	w.WriteHeader(http.StatusAccepted)

	// The path is /v1/stations/{id}/...
	station := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/stations/"), "/")[0]

	time.AfterFunc(commandDelay, func() { c.hangUp(station) })
}

// hangUp ends each connection of a station.
func (c *wrongCSMS) hangUp(station string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for conn := range c.conns[station] {
		go func() { _ = conn.CloseNow() }()
	}
}

func (c *wrongCSMS) add(station string, conn *websocket.Conn) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conns[station] == nil {
		c.conns[station] = map[*websocket.Conn]struct{}{}
	}

	c.conns[station][conn] = struct{}{}
}

func (c *wrongCSMS) remove(station string, conn *websocket.Conn) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.conns[station], conn)
}

// serveStation answers the CALLs of one station until it is silent.
func (c *wrongCSMS) serveStation(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		Subprotocols: []string{"ocpp1.6", "ocpp2.0.1", "ocpp2.1"},
	})
	if err != nil {
		return
	}

	defer func() { _ = conn.CloseNow() }()

	station := strings.Trim(r.URL.Path, "/")
	c.add(station, conn)

	defer c.remove(station, conn)

	quiet := time.AfterFunc(quietTime, func() { _ = conn.CloseNow() })
	defer quiet.Stop()

	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}

		quiet.Reset(quietTime)

		got, ok := readCall(station, data)
		if !ok {
			continue
		}

		for _, msg := range c.answer(got) {
			if err := conn.Write(r.Context(), msg.kind, []byte(msg.text)); err != nil {
				return
			}
		}
	}
}

// readCall returns the CALL in data. It reports false for another message.
func readCall(station string, data []byte) (call, bool) {
	var (
		frame  []json.RawMessage
		action string
	)

	if json.Unmarshal(data, &frame) != nil || len(frame) != elementsCall ||
		string(frame[indexType]) != frameCall || json.Unmarshal(frame[indexAction], &action) != nil {
		return call{}, false
	}

	return call{station: station, uniqueID: string(frame[indexUniqueID]), action: action}, true
}

// text returns one text message.
func text(content string) []message {
	return []message{{kind: websocket.MessageText, text: content}}
}

// result returns a CALLRESULT with payload.
func result(got call, payload string) []message {
	return text(`[3,` + got.uniqueID + `,` + payload + `]`)
}

// now returns the time of the CSMS as a dateTime.
func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// boots answers a BootNotification as every OCPP version wants it. It returns
// nil for another action.
func boots(got call) []message {
	if got.action != actionBoot {
		return nil
	}

	return result(got, `{"status":"Accepted","interval":300,"currentTime":"`+now()+`"}`)
}
