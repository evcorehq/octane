// SPDX-License-Identifier: MIT

package ocpp201

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// Length of BasicAuthPassword, in characters (requirement A00.FR.205).
const (
	minPassword = 16
	maxPassword = 64
)

// passwordCharacters are the characters of a passwordString next to the
// letters and the digits (OCPP 2.0.1 Part 2, section 2.1.1).
const passwordCharacters = "*-_=:+|@."

var (
	// errPasswordForm is returned for a BasicAuthPassword that breaks the
	// specification. The message leaves out the value: it is a secret.
	errPasswordForm = errors.New("BasicAuthPassword: want a passwordString of 16 to 64 characters")

	// errNoNewPassword is returned when the station has no new password.
	errNoNewPassword = errors.New("the CSMS sent no new password in this story")
)

// newPassword returns the second password of the run (ADR 0027).
func newPassword(state api.State) (any, error) {
	if _, err := state.Security().Password(); err != nil {
		return nil, fmt.Errorf("new password: %w", err)
	}

	return state.Security().NextPassword(), nil
}

// isPassword reports whether value is a BasicAuthPassword.
func isPassword(value any) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}

	length := utf8.RuneCountInString(text)

	return length >= minPassword && length <= maxPassword && !strings.ContainsFunc(text, isNotPasswordCharacter)
}

func isNotPasswordCharacter(char rune) bool {
	switch {
	case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
		return false
	default:
		return !strings.ContainsRune(passwordCharacters, char)
	}
}

// holdsPassword reports whether a payload of the story names the new password.
func holdsPassword(value any) bool {
	return strings.Contains(fmt.Sprint(value), "<"+namePassword+">")
}

// stationStoresNewPassword implements:
//
//	station {station:string} stores the new password
//
// From now on the station connects with the password that the CSMS sent in the
// place of the value "<new-password>".
func stationStoresNewPassword(_ context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	value, _ := keptValue(state, namePassword)

	password, ok := value.(string)
	if !ok {
		return fmt.Errorf("ocpp201: station %q: %w", station, errNoNewPassword)
	}

	lifecycle.SetStationPassword(state, station, password)

	return nil
}
