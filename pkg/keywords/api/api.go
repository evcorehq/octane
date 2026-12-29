// SPDX-License-Identifier: MIT

// Package api defines the public types and interfaces that every
// OCTANE keyword library consumes. It is the contract surface
// between story authors, keyword authors, and the runtime.
//
// This package contains only type definitions, enumerations, and
// interface contracts. It has no implementation logic, no
// third-party dependencies, and no imports beyond the standard
// library.
//
// # Core types
//
// [Func] is the function signature every keyword author implements.
// [Keyword] is the registration record that binds a [Func] to its
// [Pattern], [Layer], and [OCPPVersion].
// [Args] holds the named parameter values extracted by the pattern
// matcher; its typed accessors (String, Int, Duration, …) panic on
// missing keys as a registry-bug signal.
//
// # Layer and version enumerations
//
// [Layer] and [OCPPVersion] control how the registry resolves step
// text to keyword functions. Domain-layer keywords scoped to a
// specific OCPP version take precedence over primitive-layer keywords;
// see ADR 0007 for the full resolution rules.
//
// # Runtime interfaces
//
// [State] and [Station] are the runtime's surface as seen by keyword
// functions. [State] is an interface; [Station] is the wire I/O
// interface. [State.Station] returns a [StationValue] that embeds
// [Station] and promotes all its methods. Keyword libraries can be
// unit-tested against mocks without importing the runtime or transport
// packages. For unit testing, use the test doubles in
// pkg/keywords/api/mock.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// ErrNotSupported marks a step that cannot run against the CSMS under
// test, because the control adapter cannot do the operator action the
// step needs (ADR 0021 answer "501 not_supported"). A keyword returns an
// error that wraps it, and the runner ends the story as skipped with the
// reason "cannot run against this CSMS" instead of failed (ADR 0026). It
// is not a conformance verdict: the wire never showed the behaviour.
var ErrNotSupported = errors.New("cannot run against this CSMS")

// ErrSetup marks a step that could not do its work because the test setup
// is wrong, for example a control adapter that nobody can reach. The story
// still fails, but its report says that the setup is the reason and not the
// CSMS (ADR 0034).
var ErrSetup = errors.New("the test setup is wrong")

// Layer identifies the keyword library layer. OCTANE has exactly
// two layers per ADR 0007 and constitution principle XII (no
// CSMS-specific adaptation surface): primitive and domain.
//
// Resolution order is domain first, then primitive. A domain
// keyword matching the active OCPP version always wins over a
// primitive keyword with the same pattern.
type Layer int

const (
	// LayerPrimitive marks transport-level keywords that are
	// OCPP-version-agnostic (e.g., "open WebSocket to {url:string}",
	// "wait {d:duration}"). Primitive keywords serve as escape
	// hatches; domain keywords compose them.
	LayerPrimitive Layer = iota + 1

	// LayerDomain marks OCPP-semantic keywords scoped to a
	// specific OCPP version (e.g., "station {station:string}
	// sends BootNotification with reason {reason:string}").
	// Domain keywords are the primary authoring surface for
	// story files.
	LayerDomain
)

// String returns the canonical lowercase name for a Layer value.
func (l Layer) String() string {
	switch l {
	case LayerPrimitive:
		return "primitive"
	case LayerDomain:
		return "domain"
	default:
		return "unknown"
	}
}

// OCPPVersion identifies the OCPP protocol version a keyword
// targets. The enum exists solely as a registry filter; no
// version-specific message logic appears in this package.
//
// When the resolver runs against a story declaring a specific
// OCPP version, only domain keywords registered for that version
// (plus all primitive keywords) are eligible for matching.
// Domain keywords registered for a different OCPP version are
// invisible.
type OCPPVersion int

const (
	// OCPP16 represents OCPP 1.6 (JSON / OCPP-J 1.6).
	OCPP16 OCPPVersion = iota + 1

	// OCPP201 represents OCPP 2.0.1 (JSON / OCPP-J 2.0.1).
	OCPP201

	// OCPP21 represents OCPP 2.1 (JSON / OCPP-J 2.1).
	OCPP21
)

// The version strings of the OCPP versions, as stories, settings and the
// control contract write them.
const (
	version16  = "1.6"
	version201 = "2.0.1"
	version21  = "2.1"
)

// ParseOCPPVersion returns the OCPPVersion whose [OCPPVersion.String] is
// text, and false when OCTANE has no such version.
func ParseOCPPVersion(text string) (OCPPVersion, bool) {
	switch text {
	case version16:
		return OCPP16, true
	case version201:
		return OCPP201, true
	case version21:
		return OCPP21, true
	default:
		return 0, false
	}
}

// String returns the human-readable version string for an
// OCPPVersion value (e.g., "1.6").
func (v OCPPVersion) String() string {
	switch v {
	case OCPP16:
		return version16
	case OCPP201:
		return version201
	case OCPP21:
		return version21
	default:
		return "unknown"
	}
}

// Subprotocol returns the WebSocket subprotocol of the version, for example
// "ocpp2.0.1" (OCPP-J 1.6 section 3.1.2, OCPP 2.0.1 Part 4 section 3.1.2).
func (v OCPPVersion) Subprotocol() string {
	return "ocpp" + v.String()
}

// State is the runtime's surface as seen by keyword functions.
// It exposes station registration and lookup, a deterministic
// clock, and structured logging.
//
// State is an interface so that keyword libraries can be
// unit-tested against a mock (see pkg/keywords/api/mock) without
// importing pkg/runner/ or any network library. The runtime's
// concrete implementation satisfies this interface and is injected
// by the runner at execution time.
//
// Keywords MUST call [State.Now] instead of [time.Now] so that
// the runtime can inject a deterministic clock and produce
// byte-identical reports across runs (constitution principle IV).
//
// The surface is intentionally minimal per ADR 0007. New methods
// require an ADR amendment and reviewer approval.
type State interface {
	// Station returns the [Station] handle identified by the
	// given name. The name corresponds to the station handle
	// declared in the story's Given block (e.g., "CP01").
	//
	// An error is returned if the station handle is not known
	// to the current scenario — typically because it was not
	// declared or has already been torn down.
	Station(handle string) (StationValue, error)

	// RegisterStation binds station to handle so that subsequent
	// [State.Station] calls can retrieve it. Registering the same
	// handle twice replaces the previous entry. This method is
	// called by the open-WebSocket primitive keyword after a
	// successful [transport.Dial] to make the live connection
	// available to subsequent steps.
	RegisterStation(handle string, station Station)

	// Now returns the current time from the runtime's clock.
	// Keywords MUST use this instead of [time.Now] to preserve
	// determinism across runs (constitution principle IV).
	Now() time.Time

	// Sleep blocks until d has elapsed on the runtime's clock, or
	// until ctx is cancelled. Keywords MUST use this instead of
	// [time.Sleep] so that the runtime can inject a deterministic
	// clock and tests complete without real wall-clock delay
	// (constitution principle IV).
	//
	// Returns [context.Canceled] or [context.DeadlineExceeded] if
	// the context is done before d elapses.
	Sleep(ctx context.Context, d time.Duration) error

	// Stash stores value under key in the scenario's scratch
	// space. Keywords use it to pass data between steps, such
	// as the transaction id of a station. Keys are scoped to the
	// current story and are not persisted across runs.
	//
	// A common key convention is
	// "<package>:<value>:<station>".
	Stash(key string, value any)

	// Pop retrieves and removes the value stored under key.
	// Returns the value and true if the key exists; returns
	// nil and false if it does not.
	Pop(key string) (any, bool)

	// Logf emits a structured log line scoped to the current
	// step execution. The format string and arguments follow
	// [fmt.Sprintf] conventions. Log output appears in the
	// run report under the step that produced it.
	Logf(format string, args ...any)

	// CSMSBaseURL returns the base WebSocket URL of the CSMS under test,
	// as given by --csms-endpoint or a connection profile. Lifecycle domain
	// keywords construct per-station URLs by appending "/" + stationHandle
	// to this value (e.g. "ws://localhost:9210" → "ws://localhost:9210/CP01").
	//
	// An empty string means no CSMS endpoint has been configured; lifecycle
	// keywords must return a descriptive error in that case rather than
	// attempting a connection.
	CSMSBaseURL() string

	// StationID returns the identity with which the station of the handle
	// connects to the CSMS. It is the handle itself, or an identity of this
	// story alone when the run gives each story its own stations (ADR 0046).
	StationID(handle string) string

	// Control returns the client for the control contract (ADR 0021),
	// or nil when no control endpoint is configured. Keywords that
	// stand for an operator step call it when it is not nil; when it is
	// nil they log the step for a person, as before ADR 0021.
	Control() Controller

	// Security returns the settings for connections with an OCPP 1.6
	// security profile (ADR 0027). It is the zero value when none is
	// configured.
	Security() Security

	// RunValue returns the JSON value that the operator gives this run under
	// name (ADR 0031), and false when there is none.
	RunValue(name string) (json.RawMessage, bool)

	// Fleet returns the server that runs a fleet of virtual stations (ADR
	// 0032), or nil when none is configured. The runtime stops a fleet that
	// the story started when the story ends.
	Fleet() FleetServer
}

// Controller is the control contract of ADR 0021, as keywords see it.
// pkg/control provides the HTTP implementation. A control call only sets
// up a test; keywords decide every verdict from the wire. When the adapter
// cannot do an operation, the error a method returns matches
// [ErrNotSupported] with [errors.Is].
type Controller interface {
	// RegisterStation registers the station identity with the CSMS.
	// Registering a station the CSMS knows already sets its values again.
	RegisterStation(ctx context.Context, stationID string, station StationRegistration) error

	// SetBootNotificationResponse sets how the CSMS answers the next
	// BootNotification of the station.
	SetBootNotificationResponse(ctx context.Context, stationID, status string, interval int) error

	// ProvisionIDToken makes the CSMS know the id token idTag, with what
	// token says about it.
	ProvisionIDToken(ctx context.Context, idTag string, token IDToken) error

	// SendCommand asks the CSMS to send command to the station.
	SendCommand(ctx context.Context, stationID string, command Command) error

	// LimitTransaction makes the CSMS limit the transaction of the station to
	// limit, a TransactionLimitType of OCPP 2.1 (use case E16).
	LimitTransaction(ctx context.Context, stationID string, limit json.RawMessage) error

	// ProvideChargingProfiles sets whether the CSMS answers the charging needs
	// of an EV at the station with a charging profile (OCPP 2.1 use case K18).
	ProvideChargingProfiles(ctx context.Context, stationID string, provide bool) error

	// Pay makes a driver pay at a payment terminal for the station (OCPP 2.1
	// use case C24).
	Pay(ctx context.Context, stationID string, payment json.RawMessage) error

	// ScanQRCode makes a driver scan the QR code of the station and pay on the
	// web page behind it (OCPP 2.1 use case C25).
	ScanQRCode(ctx context.Context, stationID string, scan json.RawMessage) error
}

// Command is a request that the operator asks the CSMS to send to a station.
type Command struct {
	// OCPPVersion is the version of OCPP that the station speaks: "1.6", "2.0.1"
	// or "2.1". It decides which actions a CSMS can send (ADR 0049).
	OCPPVersion string
	// Action is the name of the message, for example "Reset".
	Action string
	// Payload is the payload of the request, a JSON object.
	Payload json.RawMessage
}

// IDToken is what the CSMS stores about an id token.
type IDToken struct {
	// OCPPVersion is the version of OCPP whose rules the id token follows:
	// "1.6", "2.0.1" or "2.1" (ADR 0049).
	OCPPVersion string
	// Status is the authorization status, for example "Blocked" (OCPP 1.6
	// section 7.2, OCPP 2.0.1 Part 2, AuthorizationStatusEnumType).
	Status string
	// Type is the type of an OCPP 2.x id token, for example "ISO14443": an
	// IdTokenEnumType in OCPP 2.0.1 (Part 2, section 3.43), and a text of at
	// most 20 characters in OCPP 2.1 (Part 2, section 2.61). It is empty for
	// OCPP 1.6, which has no types.
	Type string
	// GroupID is the group of an OCPP 2.x id token: the idToken of its
	// groupIdToken, or empty.
	GroupID string
	// GroupType is the type of the groupIdToken, which is an IdTokenType too. It
	// is required with GroupID (ADR 0049).
	GroupType string
	// ParentIDTag is the parentIdTag of an OCPP 1.6 idTag (section 7.27), or
	// empty.
	ParentIDTag string
	// Account is a JSON object with what else the CSMS knows about the driver
	// in OCPP 2.1, such as the money on a prepaid card (ADR 0031), or nil.
	Account json.RawMessage
}

// Func is the function signature every keyword author implements.
// A non-nil return marks the step as failed; the error message
// becomes the finding text in the run report. The
// [context.Context] carries cancellation and the per-step timeout.
// [State] provides runtime services (station lookup, deterministic
// clock, logging). [Args] holds the named parameter values
// extracted by the pattern matcher.
//
// Keyword bodies should not call [time.Now] directly; use
// [State.Now] instead so that the runtime can inject a
// deterministic clock (constitution principle IV).
type Func func(ctx context.Context, state State, args Args) error

// Keyword is the registration record for a single keyword. It
// binds a human-readable [Pattern] to a [Func] and declares the
// keyword's layer and optional OCPP version scope.
//
// Keywords are registered at program startup with
// registry.Register. The registry validates that no two keywords
// share the same (Layer, OCPPVersion, Pattern) tuple; a collision
// causes a startup panic.
//
// Example registration:
//
//	registry.Register(api.Keyword{
//	    Pattern:     "station {station:string} sends BootNotification",
//	    Layer:       api.LayerDomain,
//	    OCPPVersion: api.OCPP16,
//	    Func: func(ctx context.Context, s api.State, a api.Args) error {
//	        // ... drives the wire ...
//	        return nil
//	    },
//	})
type Keyword struct {
	// Pattern is the step-matching pattern using {name:type}
	// placeholder syntax (e.g., "wait {d:duration}"). The
	// pattern matcher compares step text against this string
	// case-insensitively; whitespace in the pattern matches one
	// or more whitespace characters in the step.
	Pattern string

	// Layer identifies whether this keyword belongs to the
	// primitive (transport-level) or domain (OCPP-semantic)
	// layer. Resolution order is domain first, then primitive.
	Layer Layer

	// OCPPVersion scopes the keyword to a specific OCPP
	// version. Domain-layer keywords MUST set this to a
	// non-zero value (OCPP16, OCPP201 or OCPP21).
	// Primitive-layer keywords leave this as the zero value,
	// indicating they are version-agnostic and visible to all
	// stories regardless of the declared OCPP version.
	OCPPVersion OCPPVersion

	// Func is the Go function that executes the keyword's
	// logic. It receives the runtime state and the bound
	// arguments extracted from the step text by the pattern
	// matcher. A non-nil return marks the step as failed.
	Func Func

	// Requirement is the requirement that the CSMS breaks when
	// the step fails and names none itself, such as
	// "A04.FR.03" (ADR 0042). It is empty for a keyword that
	// checks nothing about the CSMS, and for one whose
	// requirement depends on the story.
	Requirement string
}
