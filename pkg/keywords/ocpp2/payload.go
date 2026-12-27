// SPDX-License-Identifier: MIT

package ocpp2

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/internal/redact"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// The names in angle brackets that do not stand for a kept value.
const (
	nameNow      = "now"
	nameAny      = "any"
	nameNone     = "none"
	namePassword = "new-password"
	// nameCertificate is the test root certificate of OCTANE, in PEM form.
	nameCertificate = "certificate"
	// nameSigningRequest is a Certificate Signing Request for a new key pair of
	// the station.
	nameSigningRequest = "certificate-signing-request"
	// nameSignedCertificate is the certificate that the CSMS gives for the last
	// Certificate Signing Request.
	nameSignedCertificate = "signed-certificate"
	nameSeparator         = "|"
	// endOfList is the last element of a list that must have no more.
	endOfList = "<" + nameNone + ">"
	// eachOf is the first element of a list whose elements all match the next one.
	eachOf = "<each>"
	// otherThan comes before the name of a value that must be another one:
	// "<second!first>" keeps a value as second that is not the one of first.
	otherThan = "!"
)

var (
	errUnknownAction   = errors.New("the OCPP version has no such message")
	errNoResponse      = errors.New("the message has no response")
	errInvalidPayload  = errors.New("the payload of the step must be a JSON object")
	errTrailingText    = errors.New("more text comes after the JSON value")
	errExpectationOnly = errors.New("only an expected payload can hold this value")
	errSentOnly        = errors.New("only a payload that a step sends can hold this value")
	errNoneInList      = errors.New(`a list can hold "<none>" only at the end`)
	errEachInList      = errors.New(`"<each>" is only for the start of a list and must have one element after it`)
	errNotKept         = errors.New("the story keeps no value")
	errMismatch        = errors.New("the payload does not match")
)

// storyMistake returns err as one of the story. It breaks no requirement of the
// CSMS (ADR 0042).
func storyMistake(err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%w: %w", api.ErrSetup, err)
}

// readPayload reads the JSON object that a step holds in its argument payload.
// Without the argument it returns an empty object. Numbers keep their text.
func readPayload(args api.Args) (map[string]any, error) {
	if !args.Has("payload") {
		return map[string]any{}, nil
	}

	object, err := readObject([]byte(args.String("payload")))

	return object, storyMistake(err)
}

func readObject(data []byte) (map[string]any, error) {
	var object map[string]any
	if err := readJSON(data, &object); err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidPayload, err)
	}

	if object == nil {
		return nil, errInvalidPayload
	}

	return object, nil
}

// readJSON reads the one JSON value of data into target. Numbers keep their text.
func readJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(target); err != nil {
		return err //nolint:wrapcheck // the callers say what they read
	}

	// More is false before a "}" or a "]" that has no start, so only the end of
	// the text shows that nothing comes after the value.
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errTrailingText
	}

	return nil
}

// validPayload returns what [buildPayload] returns, as a message that valid
// accepts.
func validPayload(state api.State, args api.Args, valid Check) (json.RawMessage, error) {
	payload, err := buildPayload(state, args)
	if err != nil {
		return nil, err
	}

	payload, err = valid(payload)

	return payload, storyMistake(err)
}

// buildPayload reads the payload of a step and puts the values in the place of
// the names in angle brackets.
func buildPayload(state api.State, args api.Args) (json.RawMessage, error) {
	object, err := readPayload(args)
	if err != nil {
		return nil, err
	}

	built, err := build(state, args.String("station"), object)
	if err != nil {
		return nil, storyMistake(err)
	}

	encoded, err := json.Marshal(built)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidPayload, err)
	}

	return encoded, nil
}

// build returns value with the values in the place of the names in angle
// brackets.
func build(state api.State, station string, value any) (any, error) {
	switch value := value.(type) {
	case map[string]any:
		// The keys go in order, so the same story always keeps the same
		// values.
		for _, name := range slices.Sorted(maps.Keys(value)) {
			built, err := build(state, station, value[name])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}

			value[name] = built
		}

		return value, nil
	case []any:
		for index, item := range value {
			built, err := build(state, station, item)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", index, err)
			}

			value[index] = built
		}

		return value, nil
	case string:
		return buildText(state, station, value)
	default:
		return value, nil
	}
}

func buildText(state api.State, station, text string) (any, error) {
	name, ok := bracketed(text)
	if !ok {
		return text, nil
	}

	if isExpectation(name) {
		return nil, fmt.Errorf("%w: %q", errExpectationOnly, text)
	}

	if moment, ok := timeOf(state, name); ok {
		return moment, nil
	}

	if kept, ok := keptValue(state, name); ok {
		return kept, nil
	}

	return newValue(state, station, name)
}

// isExpectation reports whether only an expected payload can hold name.
func isExpectation(name string) bool {
	return name == nameAny || name == nameNone || "<"+name+">" == eachOf ||
		strings.Contains(name, otherThan) || name == nameSignedCertificate || name == nameEXIMessage ||
		strings.HasPrefix(name, prefixOCSPResponse) || strings.Contains(name, nameSeparator)
}

// newValue makes the value of a name that the story uses for the first time.
func newValue(state api.State, station, name string) (any, error) {
	if message, ok := evRequest(name); ok {
		return message, nil
	}

	switch name {
	case namePassword:
		return newPassword(state)
	case nameCertificate:
		return lifecycle.TestCertificate(), nil
	case nameSigningRequest:
		return lifecycle.NewSigningRequest(state, station) //nolint:wrapcheck // the callers name the station
	default:
		// The clock makes the identifier another one in each run. A CSMS
		// keeps the transactions of earlier runs.
		created := fmt.Sprintf("%s-%x", name, state.Now().UnixNano())
		keepValue(state, name, created)

		return created, nil
	}
}

// bracketed returns the name of a text such as "<now>".
func bracketed(text string) (string, bool) {
	if !strings.HasPrefix(text, "<") || !strings.HasSuffix(text, ">") {
		return "", false
	}

	name := text[1 : len(text)-1]

	return name, name != ""
}

// timeOf returns the time that a name such as "now" or "now+60s" stands for,
// as a dateTime in UTC (Part 2, section 2.1.1).
func timeOf(state api.State, name string) (string, bool) {
	shift, ok := shiftOf(name)
	if !ok {
		return "", false
	}

	return state.Now().UTC().Add(shift).Format("2006-01-02T15:04:05.000Z07:00"), true
}

// shiftOf returns the time from now to the time that name stands for.
func shiftOf(name string) (time.Duration, bool) {
	offset, ok := strings.CutPrefix(name, nameNow)
	if !ok || offset == "" {
		return 0, ok
	}

	shift, err := time.ParseDuration(offset)

	return shift, err == nil
}

// matcher compares a Payload on the wire with the one that a story wants. fresh
// holds the values that the story names here for the first time.
type matcher struct {
	state api.State
	// station is the one that got the message.
	station string
	fresh   map[string]any
	// secret means that the Payload holds a password. Then an error does not
	// show it (constitution principle X).
	secret bool
}

// match checks that got, a Payload on the wire, is what the story wants. The
// story keeps the values of the names in angle brackets only when it is.
func match(state api.State, station string, want, got map[string]any) error {
	if err := checkWanted(want); err != nil {
		return storyMistake(err)
	}

	compare := matcher{state: state, station: station, fresh: map[string]any{}, secret: holdsPassword(want)}

	if err := compare.value("", want, got); err != nil {
		return err
	}

	for name, value := range compare.fresh {
		keepValue(state, name, value)
	}

	return nil
}

// checkWanted returns an error when value, which a story expects, holds a name in
// angle brackets that no message can match.
func checkWanted(value any) error {
	switch value := value.(type) {
	case map[string]any:
		for _, name := range slices.Sorted(maps.Keys(value)) {
			if err := checkWanted(value[name]); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	case []any:
		return checkWantedList(value)
	case string:
		if value == eachOf {
			return errEachInList
		}

		name, _ := bracketed(value)
		if _, isTime := shiftOf(name); isTime && name != nameNow {
			return fmt.Errorf("%w: %q", errSentOnly, value)
		}
	default:
	}

	return nil
}

func checkWantedList(list []any) error {
	if last := slices.Index(list, any(endOfList)); last >= 0 && last < len(list)-1 {
		return errNoneInList
	}

	if len(list) == 2 && list[0] == eachOf {
		return checkWanted(list[1])
	}

	for _, item := range list {
		if err := checkWanted(item); err != nil {
			return err
		}
	}

	return nil
}

// value compares one value. path names it in the error.
func (m *matcher) value(path string, want, got any) error {
	switch want := want.(type) {
	case map[string]any:
		return m.object(path, want, got)
	case []any:
		return m.list(path, want, got)
	case string:
		return m.text(path, want, got)
	case json.Number:
		if !equalValues(path, want, got) {
			return mismatch(path, want, got)
		}

		return nil
	default:
		if want != got {
			return mismatch(path, want, got)
		}

		return nil
	}
}

// equalNumbers reports whether two numbers have the same value: 1.50 is 1.5. An
// exponent that big.Rat refuses leaves the text to compare.
func equalNumbers(a, b json.Number) bool {
	if a == b {
		return true
	}

	left, okLeft := new(big.Rat).SetString(a.String())
	right, okRight := new(big.Rat).SetString(b.String())

	return okLeft && okRight && left.Cmp(right) == 0
}

// equalValues reports whether two JSON values at path are the same. Their numbers
// can have another form, and their identifiers another case.
func equalValues(path string, a, b any) bool {
	switch left := a.(type) {
	case string:
		right, isText := b.(string)

		return isText && equalTexts(path, left, right)
	case json.Number:
		right, isNumber := b.(json.Number)

		return isNumber && equalNumbers(left, right)
	case map[string]any:
		right, isObject := b.(map[string]any)

		return isObject && equalObjects(path, left, right)
	case []any:
		right, isList := b.([]any)

		return isList && slices.EqualFunc(left, right, func(a, b any) bool { return equalValues(path, a, b) })
	default:
		return a == b
	}
}

func equalTexts(path, a, b string) bool {
	return a == b || hasNoCase(path) && strings.EqualFold(a, b)
}

func equalObjects(path string, a, b map[string]any) bool {
	for name, value := range a {
		other, present := b[name]
		if !present || !equalValues(path+"."+name, value, other) {
			return false
		}
	}

	return len(a) == len(b)
}

// hasNoCase reports whether the field at path is an identifierString, which has
// no case (Part 2, section 2.1.4).
func hasNoCase(path string) bool {
	fields := strings.Split(path, ".")

	switch last := len(fields) - 1; fields[last] {
	case "additionalIdToken", "checksum", "controlId", "id", "idToken", "idTokens", "issuerNameHash",
		"prioritizedEMAIDs", "pspRef", fieldSerialNumber, "supersededIds", "transactionId":
		return true
	case "name", "instance":
		return last > 0 && (fields[last-1] == "component" || fields[last-1] == "variable")
	default:
		return false
	}
}

func (m *matcher) object(path string, want map[string]any, got any) error {
	object, ok := got.(map[string]any)
	if !ok {
		return mismatch(path, "an object", got)
	}

	for _, name := range slices.Sorted(maps.Keys(want)) {
		field := strings.TrimPrefix(path+"."+name, ".")
		value, present := object[name]

		switch {
		case want[name] == endOfList:
			if present {
				return mismatch(field, "no field", value)
			}
		case !present && mayBeAbsent(want[name]):
		case !present:
			return fmt.Errorf("%w: %s is missing, want %v", errMismatch, field, want[name])
		default:
			if err := m.value(field, want[name], value); err != nil {
				return err
			}
		}
	}

	return nil
}

// mayBeAbsent reports whether want is a choice with "none" in it, such as
// "<none|ChargingOnly>".
func mayBeAbsent(want any) bool {
	text, ok := want.(string)
	if !ok {
		return false
	}

	name, _ := bracketed(text)

	return strings.Contains(name, nameSeparator) && slices.Contains(strings.Split(name, nameSeparator), nameNone)
}

// list checks that each wanted element matches another element of got. The
// elements may be in another order. got may have more of them, unless want ends
// with endOfList.
func (m *matcher) list(path string, want []any, got any) error {
	list, ok := got.([]any)
	if !ok {
		return mismatch(path, "a list", got)
	}

	if len(want) == 2 && want[0] == eachOf {
		return m.each(path, want[1], list)
	}

	if last := len(want) - 1; last >= 0 && want[last] == endOfList {
		want = want[:last]

		if len(list) != len(want) {
			return mismatch(path, fmt.Sprintf("a list of %d", len(want)), fmt.Sprintf("a list of %d", len(list)))
		}
	}

	missing := m.unmatched(path, want, list)
	if missing < 0 {
		return nil
	}

	shown := ""
	if !m.secret {
		shown = ": " + shownValue(path, got)
	}

	return fmt.Errorf(
		"%w: %s has no element %v (number %d of the story)%s", errMismatch, path, want[missing], missing+1, shown,
	)
}

// each checks that list has elements and that all of them match want.
func (m *matcher) each(path string, want any, list []any) error {
	if len(list) == 0 {
		return fmt.Errorf("%w: %s is an empty list", errMismatch, path)
	}

	for _, item := range list {
		if err := m.value(path, want, item); err != nil {
			return err
		}
	}

	return nil
}

func (m *matcher) text(path, want string, got any) error {
	name, ok := bracketed(want)

	switch {
	case !ok:
		if !equalValues(path, want, got) {
			return mismatch(path, want, got)
		}

		return nil
	case strings.Contains(name, nameSeparator):
		if text, isText := got.(string); !isText || !slices.Contains(strings.Split(name, nameSeparator), text) {
			return mismatch(path, "one of "+name, got)
		}

		return nil
	case strings.Contains(name, otherThan):
		name, other, _ := strings.Cut(name, otherThan)

		return cmp.Or(m.differs(path, other, got), m.kept(path, name, got))
	case strings.HasPrefix(name, prefixOCSPResponse):
		hashData, _ := keptValue(m.state, strings.TrimPrefix(name, prefixOCSPResponse))

		return because(path, checkOCSPResponse(got, hashData))
	default:
		return m.named(path, name, got)
	}
}

// named compares got with what a name in angle brackets stands for.
func (m *matcher) named(path, name string, got any) error {
	switch name {
	case nameAny:
		return nil
	case nameNow:
		return because(path, checkNow(m.state, got))
	case nameCertificate:
		return because(path, checkCertificate(m.state, got))
	case nameEXIMessage:
		return because(path, checkEXI(got))
	case nameSignedCertificate:
		chain, ok := got.(string)
		if !ok {
			return mismatch(path, "a certificate chain", got)
		}

		return because(path, lifecycle.KeepSignedCertificate(m.state, m.station, chain))
	case namePassword:
		if !isPassword(got) {
			return fmt.Errorf("%w: %s: %w", errMismatch, path, errPasswordForm)
		}

		return m.kept(path, name, got)
	default:
		return m.kept(path, name, got)
	}
}

// differs checks that got is not the value that the story keeps under name.
func (m *matcher) differs(path, name string, got any) error {
	kept, ok := m.known(name)
	if !ok {
		return storyMistake(fmt.Errorf("%w: <%s>", errNotKept, name))
	}

	if equalValues(path, kept, got) {
		return mismatch(path, "a value other than <"+name+">", got)
	}

	return nil
}

// known returns the value that the story keeps under name, also when it comes
// from this Payload.
func (m *matcher) known(name string) (any, bool) {
	if value, ok := m.fresh[name]; ok {
		return value, true
	}

	return keptValue(m.state, name)
}

// checkNow checks that got is the current time of the CSMS.
func checkNow(state api.State, got any) error {
	moment, err := time.Parse(time.RFC3339, fmt.Sprint(got))
	if err != nil {
		return fmt.Errorf("want a dateTime: %w", err)
	}

	return lifecycle.CheckCurrentTime(state, moment) //nolint:wrapcheck // the caller names the field
}

// kept compares got with the value that the story keeps under name, or keeps
// got when there is none yet.
func (m *matcher) kept(path, name string, got any) error {
	want, ok := m.known(name)
	if !ok {
		m.fresh[name] = got

		return nil
	}

	if !equalValues(path, want, got) {
		return mismatch(path, shownValue(path, want), got)
	}

	return nil
}

// because returns the mismatch at path that err explains, or nil without one.
func because(path string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%w: %s: %w", errMismatch, path, err)
}

func mismatch(path string, want, got any) error {
	return fmt.Errorf("%w: %s is %s, want %v", errMismatch, path, shownValue(path, got), want)
}

// shownValue returns the value at path for an error, without its credentials: the
// name of the field says what is one, and later the text does not show it.
func shownValue(path string, value any) string {
	value = redact.Value(path[strings.LastIndex(path, ".")+1:], value)

	switch value.(type) {
	case map[string]any, []any:
		data, err := json.Marshal(value)
		if err != nil {
			return "a value that is no JSON"
		}

		return string(redact.Frame(data))
	default:
		return fmt.Sprint(value)
	}
}

// keptValue returns the value that the story keeps under name.
func keptValue(state api.State, name string) (any, bool) {
	value, ok := state.Pop(valueKey(name))
	if ok {
		state.Stash(valueKey(name), value)
	}

	return value, ok
}

func keepValue(state api.State, name string, value any) {
	state.Stash(valueKey(name), value)
}
