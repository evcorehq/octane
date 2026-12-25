// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// Patterns and values of the certificate keywords tested in this file.
const (
	patternOperatorInstallsCertificate = "the operator asks the CSMS to send InstallCertificate" +
		" to station {station:string} with certificateType {certificateType:string}"
	patternCSMSSendInstallCertificate = "the CSMS sends InstallCertificate with certificateType" +
		" {certificateType:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsInstallCertificate = "station {station:string} responds to InstallCertificate" +
		" with status {status:string}"
	patternCSMSSendGetInstalledIDs = "the CSMS sends GetInstalledCertificateIds with certificateType" +
		" {certificateType:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsInstalledIDs = "station {station:string} responds to GetInstalledCertificateIds" +
		" with the installed certificate hashed with {algorithm:string}"
	patternOperatorDeletesCertificate = "the operator asks the CSMS to send DeleteCertificate" +
		" to station {station:string} for the installed certificate hashed with {algorithm:string}"
	patternCSMSSendDeleteCertificate = "the CSMS sends DeleteCertificate for the installed certificate" +
		" hashed with {algorithm:string} to station {station:string} within {timeout:duration}"
	patternStationRespondsDeleteCertificate = "station {station:string} responds to DeleteCertificate" +
		" with status {status:string}"

	actionInstallCertificate         = "InstallCertificate"
	actionGetInstalledCertificateIDs = "GetInstalledCertificateIds"
	actionDeleteCertificate          = "DeleteCertificate"
	manufacturerRoot                 = "ManufacturerRootCertificate"
	centralSystemRoot                = "CentralSystemRootCertificate"
	algorithmSHA256                  = "SHA256"
)

// certificateHashes holds the CertificateHashDataType of the test
// certificate for each algorithm, as `openssl ocsp -text` prints it.
func certificateHashes() map[string]map[string]any {
	const serial = "6CC0D0F27C1F544D151BB0430503B192FC34FD7F"

	return map[string]map[string]any{
		algorithmSHA256: {
			"hashAlgorithm":  algorithmSHA256,
			"issuerNameHash": "C0520A90C914B6550D6C281C2ADD9CCC4227D41DFD62C80FDEC52402B343186B",
			"issuerKeyHash":  "2322FCBD4BE28BF57909682B0833CB21D976B066F1FE1A89CCC9427DA553A051",
			"serialNumber":   serial,
		},
		"SHA384": {
			"hashAlgorithm": "SHA384",
			"issuerNameHash": "567FF248D59963E0AF63AEB68E158A477BA36127C013FD80" +
				"3619DFE6110DE94B019395D9714A40BD51EE43FDC4A4D063",
			"issuerKeyHash": "E73042F930D6B85E37E254BD08998B7939DC3909A7004365" +
				"F6BC0D7FDC23737B7E32358C6809F727AA4EEA4EBECA471B",
			"serialNumber": serial,
		},
		"SHA512": {
			"hashAlgorithm": "SHA512",
			"issuerNameHash": "D751390D6AF30D38A9BE837A5BF346D95AC18972A10B02CDC0D0BD8CBA5ECD18" +
				"C8EACAD1C71C88EB12962670E6ED24D5B5CCC68F69BC4F1CE4DF24BCD5721095",
			"issuerKeyHash": "E1D90FBBF65AA3CCF05D4FF3055113E9EBFE3DDD22C19C27AB0347C67D8E4360" +
				"10167E214EDA7A877873A109AAE1B227233B76E6D9BF645031BBFE1F8C3E4895",
			"serialNumber": serial,
		},
	}
}

func testCertificate(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile("test_certificate.pem")
	if err != nil {
		t.Fatalf("read the test certificate: %v", err)
	}

	return string(data)
}

// commandPayload returns the payload of the only command that the CSMS was
// asked to send.
func commandPayload(t *testing.T, control *mock.Controller, action string) map[string]any {
	t.Helper()

	calls := control.Calls()
	if len(calls) != 1 || calls[0].Operation != "SendCommand" || calls[0].Args[1] != action {
		t.Fatalf("control calls: want one %s command, got %v", action, calls)
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(calls[0].Args[2]), &payload); err != nil {
		t.Fatalf("payload of %s: %v", action, err)
	}

	return payload
}

func Test_operatorInstallsCertificate(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	args := map[string]any{"station": stationHandle, "certificateType": "V2GRootCertificate"}
	if err := runKeyword(t, state, patternOperatorInstallsCertificate, args); err == nil {
		t.Error("want error for a certificateType outside the enumeration, got nil")
	}

	args["certificateType"] = manufacturerRoot

	if err := runKeyword(t, state, patternOperatorInstallsCertificate, args); err != nil {
		t.Fatalf("operatorInstallsCertificate: %v", err)
	}

	payload := commandPayload(t, control, actionInstallCertificate)
	if payload["certificateType"] != manufacturerRoot || payload["certificate"] != testCertificate(t) {
		t.Errorf("payload: want the test certificate as %s, got %v", manufacturerRoot, payload)
	}
}

func Test_installCertificate_roundTrip(t *testing.T) {
	t.Parallel()

	certificate := testCertificate(t)

	for _, tc := range []struct {
		name            string
		certificateType string
		certificate     string
		wantErr         bool
	}{
		{name: "certificate of the step", certificateType: centralSystemRoot, certificate: certificate, wantErr: false},
		{name: "other type", certificateType: manufacturerRoot, certificate: certificate, wantErr: true},
		{name: "no PEM", certificateType: centralSystemRoot, certificate: "certificate", wantErr: true},
		{
			name:            "PEM without a certificate",
			certificateType: centralSystemRoot,
			certificate:     "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n",
			wantErr:         true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			station.QueueFrame([]any{msgTypeCall, csmsUniqueID, actionInstallCertificate, map[string]any{
				"certificateType": tc.certificateType, "certificate": tc.certificate,
			}})

			err := runKeyword(t, state, patternCSMSSendInstallCertificate, map[string]any{
				"certificateType": centralSystemRoot, "station": stationHandle, "timeout": defaultTimeout,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("csmsSendsInstallCertificate: err = %v, wantErr %v", err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			err = runKeyword(t, state, patternStationRespondsInstallCertificate, map[string]any{
				"station": stationHandle, "status": statusRejected,
			})
			if err != nil {
				t.Fatalf("stationRespondsToInstallCertificate: %v", err)
			}

			payload := requireSentCallResultPayload(t, station, "stationRespondsToInstallCertificate")
			if payload["status"] != statusRejected {
				t.Errorf("payload.status: want %q, got %v", statusRejected, payload["status"])
			}
		})
	}
}

// Test_installedCertificateIDs verifies the hashes that the station reports
// (Security Whitepaper section 6.1) against values from another program.
func Test_installedCertificateIDs(t *testing.T) {
	t.Parallel()

	for algorithm, want := range certificateHashes() {
		t.Run(algorithm, func(t *testing.T) {
			t.Parallel()

			station := mock.NewMockStation()
			state := newState(t, station)
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionGetInstalledCertificateIDs,
				map[string]any{"certificateType": centralSystemRoot},
			})

			err := runKeyword(t, state, patternCSMSSendGetInstalledIDs, map[string]any{
				"certificateType": centralSystemRoot, "station": stationHandle, "timeout": defaultTimeout,
			})
			if err != nil {
				t.Fatalf("csmsSendsGetInstalledCertificateIDs: %v", err)
			}

			args := map[string]any{"station": stationHandle, "algorithm": "SHA1"}
			if err := runKeyword(t, state, patternStationRespondsInstalledIDs, args); err == nil {
				t.Error("want error for SHA1, got nil")
			}

			args["algorithm"] = algorithm

			if err := runKeyword(t, state, patternStationRespondsInstalledIDs, args); err != nil {
				t.Fatalf("stationRespondsWithInstalledCertificate: %v", err)
			}

			payload := requireSentCallResultPayload(t, station, "stationRespondsWithInstalledCertificate")
			hashes := valueAs[[]any](t, payload["certificateHashData"])

			if payload["status"] != statusAccepted || len(hashes) != 1 {
				t.Fatalf("payload: want Accepted with one certificate, got %v", payload)
			}

			requireSameHash(t, valueAs[map[string]any](t, hashes[0]), want)
		})
	}
}

// valueAs returns a decoded JSON value as T.
func valueAs[T any](t *testing.T, value any) T {
	t.Helper()

	typed, ok := value.(T)
	if !ok {
		t.Fatalf("JSON value: want %T, got %T", typed, value)
	}

	return typed
}

func requireSameHash(t *testing.T, got, want map[string]any) {
	t.Helper()

	for name, value := range want {
		gotText := valueAs[string](t, got[name])
		wantText := valueAs[string](t, value)

		if !strings.EqualFold(gotText, wantText) {
			t.Errorf("certificateHashData.%s: want %q, got %q", name, wantText, gotText)
		}
	}
}

func Test_getInstalledCertificateIDs_otherType(t *testing.T) {
	t.Parallel()

	station := mock.NewMockStation()
	state := newState(t, station)
	station.QueueFrame([]any{
		msgTypeCall, csmsUniqueID, actionGetInstalledCertificateIDs,
		map[string]any{"certificateType": manufacturerRoot},
	})

	err := runKeyword(t, state, patternCSMSSendGetInstalledIDs, map[string]any{
		"certificateType": centralSystemRoot, "station": stationHandle, "timeout": defaultTimeout,
	})
	if err == nil {
		t.Error("want error for another certificateType, got nil")
	}
}

func Test_operatorDeletesCertificate(t *testing.T) {
	t.Parallel()

	state := newState(t, mock.NewMockStation())
	control := &mock.Controller{}
	state.SetControl(control)

	err := runKeyword(t, state, patternOperatorDeletesCertificate, map[string]any{
		"station": stationHandle, "algorithm": algorithmSHA256,
	})
	if err != nil {
		t.Fatalf("operatorDeletesCertificate: %v", err)
	}

	got := valueAs[map[string]any](t, commandPayload(t, control, actionDeleteCertificate)["certificateHashData"])
	requireSameHash(t, got, certificateHashes()[algorithmSHA256])
}

func Test_deleteCertificate_roundTrip(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"", "hashAlgorithm", "issuerNameHash", "issuerKeyHash", "serialNumber"} {
		t.Run("changed "+field, func(t *testing.T) {
			t.Parallel()

			hash := certificateHashes()[algorithmSHA256]
			if field != "" {
				hash[field] = certificateHashes()["SHA512"][field]
			}

			if field == "serialNumber" {
				hash[field] = "FFF"
			}

			station := mock.NewMockStation()
			state := newState(t, station)
			station.QueueFrame([]any{
				msgTypeCall, csmsUniqueID, actionDeleteCertificate, map[string]any{"certificateHashData": hash},
			})

			err := runKeyword(t, state, patternCSMSSendDeleteCertificate, map[string]any{
				"algorithm": algorithmSHA256, "station": stationHandle, "timeout": defaultTimeout,
			})
			if wantErr := field != ""; (err != nil) != wantErr {
				t.Fatalf("csmsSendsDeleteCertificate: err = %v, wantErr %v", err, wantErr)
			}

			if field != "" {
				return
			}

			err = runKeyword(t, state, patternStationRespondsDeleteCertificate, map[string]any{
				"station": stationHandle, "status": statusAccepted,
			})
			if err != nil {
				t.Fatalf("stationRespondsToDeleteCertificate: %v", err)
			}

			payload := requireSentCallResultPayload(t, station, "stationRespondsToDeleteCertificate")
			if payload["status"] != statusAccepted {
				t.Errorf("payload.status: want %q, got %v", statusAccepted, payload["status"])
			}
		})
	}
}
