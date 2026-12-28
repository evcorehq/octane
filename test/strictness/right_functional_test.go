// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/control"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/runner"
)

const (
	indexPayload = 3

	// shortTimes replace the long ones of the stories, which only let time pass.
	oldReservation = "for 30 seconds"
	newReservation = "for 2 seconds"

	// stationPassword and stationID are what the CSMS knows about the station
	// CP01 in the runs with credentials.
	stationPassword = "password-of-CP01"
	stationID       = "EVSE-0042"
)

// rightCSMS is a CSMS that does what OCPP 1.6 asks for, in the ways that differ
// most from one CSMS to the next: it knows only the stations and id tokens that
// the operator gave it, and it numbers transactions with negative numbers, which
// the specification allows. After each boot it reads the configuration of the
// station, and it sends no command while its own CALL has no answer (OCPP-J 1.6,
// section 4.1.1).
type rightCSMS struct {
	// password is what every station must send. Empty means that a station needs
	// no credentials.
	password string

	mu          sync.Mutex
	conns       map[string]*websocket.Conn
	tokens      map[string]token
	charging    map[string]bool
	boot        map[string]string
	unanswered  map[string]string
	transaction int
	commands    int
}

// token is an id token of the rightCSMS.
type token struct {
	Status      string `json:"status"`
	ParentIDTag string `json:"parentIdTag"`
}

// startRightCSMS starts a rightCSMS. It returns the WebSocket address and a
// client of its control adapter. With a password, the CSMS refuses every station
// that does not send it.
func startRightCSMS(t *testing.T, password string) (string, *control.Client) {
	t.Helper()

	csms := &rightCSMS{
		password: password,
		conns:    map[string]*websocket.Conn{}, tokens: map[string]token{},
		charging: map[string]bool{}, boot: map[string]string{},
		unanswered: map[string]string{},
	}

	adapter := http.NewServeMux()
	adapter.HandleFunc("PUT /v1/stations/{station}", csms.register)
	adapter.HandleFunc("PUT /v1/id-tokens/{token}", csms.provision)
	adapter.HandleFunc("POST /v1/stations/{station}/commands/{action}", csms.command)

	operator := httptest.NewServer(adapter)
	t.Cleanup(operator.Close)

	stations := httptest.NewServer(http.HandlerFunc(csms.serve))
	t.Cleanup(stations.Close)

	client, err := control.New(operator.URL, "", nil)
	if err != nil {
		t.Fatalf("control client: %v", err)
	}

	return "ws" + strings.TrimPrefix(stations.URL, "http"), client
}

func (c *rightCSMS) register(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.conns[r.PathValue("station")]; !ok {
		c.conns[r.PathValue("station")] = nil
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *rightCSMS) provision(w http.ResponseWriter, r *http.Request) {
	var got token
	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tokens[r.PathValue("token")] = got

	w.WriteHeader(http.StatusNoContent)
}

// command sends the payload to the station as a CALL of action. It refuses an id
// token, and a parent of one, that the CSMS does not know.
func (c *rightCSMS) command(w http.ResponseWriter, r *http.Request) {
	var payload json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	err := c.checkTokens(payload)
	if id := c.unanswered[r.PathValue("station")]; id != "" {
		err = fmt.Errorf("%w: the station did not answer %s", os.ErrDeadlineExceeded, id)
	}

	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprintf(w, `{"error":"csms_refused","message":%q}`, err)

		return
	}

	conn := c.conns[r.PathValue("station")]
	if conn == nil {
		http.Error(w, "the station is not connected", http.StatusConflict)

		return
	}

	c.commands++
	frame := fmt.Appendf(nil, `[2,"right-%d",%q,%s]`, c.commands, r.PathValue("action"), payload)

	w.WriteHeader(http.StatusAccepted)

	// The connection outlives the request of the operator.
	_ = conn.Write(context.WithoutCancel(r.Context()), websocket.MessageText, frame)
}

// checkTokens returns an error for a command with an unknown id token.
func (c *rightCSMS) checkTokens(payload json.RawMessage) error {
	type listEntry struct {
		IDTag string `json:"idTag"`
	}

	var request struct {
		IDTag       string      `json:"idTag"`
		ParentIDTag string      `json:"parentIdTag"`
		List        []listEntry `json:"localAuthorizationList"`
	}

	if err := json.Unmarshal(payload, &request); err != nil {
		return fmt.Errorf("payload: %w", err)
	}

	tags := []string{request.IDTag}
	for _, entry := range request.List {
		tags = append(tags, entry.IDTag)
	}

	for _, tag := range tags {
		if _, ok := c.tokens[tag]; tag != "" && !ok {
			return fmt.Errorf("%w: idTag %q", os.ErrNotExist, tag)
		}
	}

	if request.ParentIDTag != "" && c.tokens[request.IDTag].ParentIDTag != request.ParentIDTag {
		return fmt.Errorf("%w: idTag %q has no parentIdTag %q", os.ErrNotExist, request.IDTag, request.ParentIDTag)
	}

	return nil
}

// serve answers the CALLs of a station that the operator registered.
func (c *rightCSMS) serve(w http.ResponseWriter, r *http.Request) {
	station := strings.Trim(r.URL.Path, "/")

	c.mu.Lock()
	_, known := c.conns[station]
	c.mu.Unlock()

	if !known {
		http.NotFound(w, r)

		return
	}

	if user, password, _ := r.BasicAuth(); c.password != "" && (user != station || password != c.password) {
		w.WriteHeader(http.StatusUnauthorized)

		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"ocpp1.6"}})
	if err != nil {
		return
	}

	defer func() { _ = conn.CloseNow() }()

	c.mu.Lock()
	c.conns[station] = conn
	delete(c.unanswered, station)
	c.mu.Unlock()

	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}

		got, ok := readCall(station, data)
		if !ok {
			c.answered(station, data)

			continue
		}

		var frame []json.RawMessage

		_ = json.Unmarshal(data, &frame)

		answer := `[3,` + got.uniqueID + `,` + c.answer(got.action, frame[indexPayload]) + `]`
		if err := conn.Write(r.Context(), websocket.MessageText, []byte(answer)); err != nil {
			return
		}

		if got.action == actionBoot {
			if err := conn.Write(r.Context(), websocket.MessageText, c.question(station)); err != nil {
				return
			}
		}
	}
}

// question returns a CALL of the CSMS that no operator asked for.
func (c *rightCSMS) question(station string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.commands++
	c.unanswered[station] = fmt.Sprintf("right-%d", c.commands)

	return fmt.Appendf(nil, `[2,%q,"GetConfiguration",{}]`, c.unanswered[station])
}

// answered notes that data, a message of the station that is no CALL, answers the
// question.
func (c *rightCSMS) answered(station string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if id := c.unanswered[station]; id != "" && strings.Contains(string(data), `"`+id+`"`) {
		delete(c.unanswered, station)
	}
}

// answer returns the payload that answers a CALL of a station.
func (c *rightCSMS) answer(action string, payload json.RawMessage) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	var request struct {
		IDTag string `json:"idTag"`
	}

	_ = json.Unmarshal(payload, &request)

	status := c.tokens[request.IDTag].Status
	if status == "" {
		status = "Invalid"
	}

	switch action {
	case actionBoot:
		return `{"status":"Accepted","interval":300,"currentTime":"` + now() + `"}`
	case actionHeartbeat:
		return `{"currentTime":"` + now() + `"}`
	case "Authorize":
		return `{"idTagInfo":{"status":"` + status + `"}}`
	case "StartTransaction":
		c.transaction--

		return fmt.Sprintf(`{"transactionId":%d,"idTagInfo":{"status":%q}}`, c.transaction, status)
	case "DataTransfer":
		return `{"status":"UnknownVendorId"}`
	default:
		return `{}`
	}
}

// labStories need a part of a lab that this test does not have: TLS, passwords,
// or a CSMS that signs certificates.
func labStories() []string {
	return []string{
		"certificate_renew",
		"station_basicauth",
		"station_clientcertificate",
		"station_password_update",
		"station_securityprofile_upgrade",
		"station_tls",
	}
}

// TestEachStoryPassesWithARightCSMS runs each OCPP 1.6 story and its
// prerequisites against a CSMS of its own that does what the story asks for. A
// story that fails would blame a CSMS that follows OCPP. Each story runs against a
// CSMS without credentials, and against one that wants a password from every
// station and knows CP01 by another identity (ADR 0045).
func TestEachStoryPassesWithARightCSMS(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join(repositoryRoot, "scenarios", "v16", "*"+storySuffix))
	if err != nil || len(files) == 0 {
		t.Fatalf("%d stories: %v", len(files), err)
	}

	stories := quickStories(t, files)
	parameters := defaultParameters(t)

	for _, file := range files {
		id := strings.TrimSuffix(filepath.Base(file), storySuffix)
		if slices.Contains(labStories(), strings.TrimSuffix(strings.TrimSuffix(id, "_accepted"), "_rejected")) {
			continue
		}

		for name, security := range map[string]api.Security{
			"open": {},
			"password": {
				DefaultProfile: api.SecurityProfileBasicAuth, StationPassword: stationPassword, StationID: stationID,
			},
		} {
			t.Run(id+"/"+name, func(t *testing.T) {
				t.Parallel()

				endpoint, operator := startRightCSMS(t, security.StationPassword)

				got, err := runner.Run(t.Context(), runner.Config{
					StoryPaths: []string{stories}, Filter: runner.Filter{IDs: []string{id}}, NoCache: true,
					CSMSEndpoint: endpoint, Control: operator, Parameters: parameters, Security: security,
				})
				if err != nil {
					t.Fatalf("run: %v", err)
				}

				for _, story := range got.Stories {
					if story.Status != runner.StatusPassed {
						t.Errorf("%s: status %v: %v", story.TestID, story.Status, story.Findings)
					}
				}
			})
		}
	}
}

// quickStories copies the stories in files to a directory, without their long
// waits. It returns the directory.
func quickStories(t *testing.T, files []string) string {
	t.Helper()

	target, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = target.Close() })

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		content = longWait.ReplaceAll(content, []byte("wait 1 seconds"))
		content = []byte(strings.ReplaceAll(string(content), oldReservation, newReservation))

		if err := target.WriteFile(filepath.Base(file), content, storyMode); err != nil {
			t.Fatal(err)
		}
	}

	return target.Name()
}
