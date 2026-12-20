// SPDX-License-Identifier: MIT

package compare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
)

// Kinds of frame, as OCPP-J 1.6, section 4.1.3, Table 2, names the message
// types. kindInvalid is a frame that is not a valid OCPP-J message.
const (
	kindCall       = "CALL"
	kindCallResult = "CALLRESULT"
	kindCallError  = "CALLERROR"
	kindInvalid    = "invalid frame"
)

// Placeholders that replace free values in a payload.
const (
	freePlaceholder     = "<free>"
	dateTimePlaceholder = "<date-time>"
)

// transactionIDField is the payload field that carries a transaction id.
// The Central System picks its value in StartTransaction.conf, and the
// same value must come back in MeterValues.req, StopTransaction.req and
// RemoteStopTransaction.req (OCPP 1.6 sections 5.12, 6.35). Compare
// replaces each value by its order of first use in the trace, so the link
// between messages is still checked.
const transactionIDField = "transactionId"

// defaultFreeFields are the payload fields whose value a CSMS chooses
// freely and no other message refers to. OCPP 1.6 lets the Central System
// pick the heartbeat interval (BootNotification.conf).
var defaultFreeFields = []string{"interval"}

// frame is one wire frame with its free values removed.
type frame struct {
	// kind is the message type, or kindInvalid.
	kind string
	// action is the action of a CALL, or of the CALL that a CALLRESULT or
	// CALLERROR answers. Empty when no CALL in the trace has the same id.
	action string
	// id is the order of first use of the message id, from 1.
	id int
	// errorCode is the error code of a CALLERROR.
	errorCode string
	// payload is the decoded payload of a CALL or CALLRESULT.
	payload any
	// raw is the frame as it was on the wire, for an invalid frame.
	raw string
}

// label names the frame in a difference, for example
// "CALL BootNotification".
func (f frame) label() string {
	if f.action == "" {
		return f.kind
	}

	return f.kind + " " + f.action
}

// normalizer turns the raw frames of one trace into frames without free
// values.
type normalizer struct {
	free    map[string]bool
	ids     map[string]int
	actions map[string]string
	txIDs   map[string]int
}

// newNormalizer returns a normalizer for one trace. free holds the names
// of the free payload fields.
func newNormalizer(free map[string]bool) *normalizer {
	return &normalizer{
		free:    free,
		ids:     map[string]int{},
		actions: map[string]string{},
		txIDs:   map[string]int{},
	}
}

// frames normalizes every frame of a trace, in order.
func (n *normalizer) frames(raws []json.RawMessage) []frame {
	out := make([]frame, len(raws))

	for idx, raw := range raws {
		out[idx] = n.frame(raw)
	}

	return out
}

// frame normalizes one wire frame.
func (n *normalizer) frame(raw json.RawMessage) frame {
	msg, err := ocpp16json.Parse(raw)
	if err != nil {
		return frame{kind: kindInvalid, raw: string(compact(raw))}
	}

	uid := msg.UniqueId().String()
	out := frame{id: n.id(uid)}

	switch typed := msg.(type) {
	case ocpp16json.Call:
		n.actions[uid] = typed.Action().String()
		out.kind = kindCall
		out.action = typed.Action().String()
		out.payload = n.payload(typed.Payload())
	case ocpp16json.CallResult:
		out.kind = kindCallResult
		out.action = n.actions[uid]
		out.payload = n.payload(typed.Payload())
	case ocpp16json.CallError:
		out.kind = kindCallError
		out.action = n.actions[uid]
		out.errorCode = typed.ErrorCode().String()
	default:
		// Parse returns only the three message types above.
	}

	return out
}

// id returns the order of first use of a message id in the trace.
func (n *normalizer) id(uid string) int {
	return firstUse(n.ids, uid)
}

// transactionID replaces a transaction id by its order of first use in the
// trace, for example "<transactionId #1>".
func (n *normalizer) transactionID(value any) string {
	return fmt.Sprintf("<%s #%d>", transactionIDField, firstUse(n.txIDs, render(value)))
}

// firstUse returns the order of first use of key in seen, from 1, and
// records key when it is new.
func firstUse(seen map[string]int, key string) int {
	if order, ok := seen[key]; ok {
		return order
	}

	order := len(seen) + 1
	seen[key] = order

	return order
}

// payload decodes a payload and replaces its free values. Numbers stay
// exact. A payload that ocpp16j accepted is valid JSON, so a decode error
// cannot happen; the raw text is kept if it does.
func (n *normalizer) payload(raw json.RawMessage) any {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var value any

	err := decoder.Decode(&value)
	if err != nil {
		return string(raw)
	}

	return n.value(value)
}

// value replaces the free values in a decoded JSON value.
func (n *normalizer) value(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return n.object(typed)
	case []any:
		for idx, item := range typed {
			typed[idx] = n.value(item)
		}

		return typed
	case string:
		if isDateTime(typed) {
			return dateTimePlaceholder
		}

		return typed
	default:
		return value
	}
}

// object replaces the free values in a decoded JSON object.
func (n *normalizer) object(object map[string]any) map[string]any {
	for _, name := range sortedKeys(object) {
		field := object[name]

		switch {
		case n.free[name]:
			object[name] = freePlaceholder
		case name == transactionIDField:
			object[name] = n.transactionID(field)
		default:
			object[name] = n.value(field)
		}
	}

	return object
}

// isDateTime reports whether s is an RFC 3339 date-time, the format of the
// OCPP 1.6 dateTime type.
func isDateTime(s string) bool {
	_, err := time.Parse(time.RFC3339Nano, s)

	return err == nil
}

// compact removes insignificant whitespace from a JSON value. A value
// that is not valid JSON is returned unchanged.
func compact(raw []byte) []byte {
	var buf bytes.Buffer

	err := json.Compact(&buf, raw)
	if err != nil {
		return raw
	}

	return buf.Bytes()
}

// diffFrames returns the first difference between two frames at the same
// position, or "" when they match.
func diffFrames(base, other frame) string {
	if base.kind != other.kind || base.action != other.action {
		return fmt.Sprintf("%s in base, %s in other", base.label(), other.label())
	}

	if base.kind == kindInvalid {
		if base.raw != other.raw {
			return fmt.Sprintf("%s: %s in base, %s in other", kindInvalid, base.raw, other.raw)
		}

		return ""
	}

	if base.id != other.id {
		return fmt.Sprintf(
			"%s: message id is id #%d in base, id #%d in other",
			base.label(),
			base.id,
			other.id,
		)
	}

	if base.errorCode != other.errorCode {
		return fmt.Sprintf(
			"%s: error code %s in base, %s in other",
			base.label(),
			base.errorCode,
			other.errorCode,
		)
	}

	if diff := diffValues("payload", base.payload, other.payload); diff != "" {
		return base.label() + ": " + diff
	}

	return ""
}

// sortedKeys returns the names of an object in sorted order, so transaction
// ids in one payload get their order of first use in a fixed order.
func sortedKeys(object map[string]any) []string {
	names := make([]string, 0, len(object))

	for name := range object {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}
