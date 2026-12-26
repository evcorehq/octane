// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/transport"
)

const attemptStation = "CS001"

var (
	// errClosed is the error of a connection that the CSMS closed.
	errClosed = io.EOF

	// errClosedIdle is that of net/http when the close comes before the request.
	errClosedIdle = errors.New("transport: dial: http: server closed idle connection")

	// errAlert is that of a TLS handshake which the CSMS ended with an alert.
	errAlert = &net.OpError{Op: "remote error", Err: tls.AlertError(42)}
)

// Only an answer from 400 to 499 refuses a station. A closed connection
// or a TLS alert refuses only a station without a valid certificate: the CSMS
// sees the password after the TLS handshake.
func TestCSMSRefusesConnection(t *testing.T) {
	t.Parallel()

	status := func(code int) error { return &transport.UpgradeRefusedError{StatusCode: code} }

	tests := []struct {
		name           string
		err            error
		badCertificate bool
		refused        bool
	}{
		{"accepted", nil, false, false},
		{"accepted a bad certificate", nil, true, false},
		{"status 399", status(399), false, false},
		{"status 400", status(400), false, true},
		{"status 499", status(499), false, true},
		{"status 500", status(500), false, false},
		{"status 500 for a bad certificate", status(500), true, false},
		{"closed", errClosed, false, false},
		{"closed for a bad certificate", errClosed, true, true},
		{"closed when idle", errClosedIdle, false, false},
		{"closed when idle for a bad certificate", errClosedIdle, true, true},
		{"TLS alert", errAlert, false, false},
		{"TLS alert for a bad certificate", errAlert, true, true},
		{"other error", context.DeadlineExceeded, false, false},
		{"other error for a bad certificate", context.DeadlineExceeded, true, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			state := mock.NewMockState()
			state.Stash(connectionAttemptKey, &connectionAttempt{
				station: attemptStation, err: test.err, badCertificate: test.badCertificate,
			})

			err := csmsRefusesConnection(t.Context(), state, api.Args{})
			if (err == nil) != test.refused {
				t.Errorf("csmsRefusesConnection() error = %v, want refused: %t", err, test.refused)
			}
		})
	}
}
