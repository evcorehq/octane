// SPDX-License-Identifier: MIT

package adaptercheck

import (
	"net/http"
	"time"
)

const (
	// Station is the identity of the station that the check registers.
	Station = "OCTANE-CHECK"

	stationPath = "/v1/stations/" + Station
	cardPath    = "/v1/id-tokens/OCTANE-CHECK"
	// oddCardPath holds the id token OCTANE/CHECK?%, with characters that an
	// adapter has to decode and that a CSMS may not take.
	oddCardPath = "/v1/id-tokens/OCTANE%2FCHECK%3F%25"
	// slashCardPath holds the id token OCTANE/CHECK. The slash is its only
	// character that an identifierString does not allow.
	slashCardPath = "/v1/id-tokens/OCTANE%2FCHECK"
	// longCardPath holds an id token of 37 characters, one more than OCPP 2.0.1
	// allows (Part 2, section 2.28).
	longCardPath = "/v1/id-tokens/OCTANE-CHECK-0123456789-0123456789-01"
	commandPath  = stationPath + "/commands/"
	clearCache16 = commandPath + "ClearCache?ocppVersion=1.6"
	clearCache21 = commandPath + "ClearCache?ocppVersion=2.1"
	unknownPath  = "/v1/stations/OCTANE-UNKNOWN/commands/ClearCache?ocppVersion=2.1"

	// printable is a password of OCPP 2.x, with characters that each version of
	// OCPP allows, and hexadecimal its hexadecimal form for OCPP 1.6.
	printable   = "octane-check-001"
	hexadecimal = "6f6374616e652d636865636b2d303031"
)

// codes gives the code of each error status of the contract.
func codes() map[int]string {
	return map[int]string{
		http.StatusBadRequest:         "invalid_request",
		http.StatusUnauthorized:       "unauthorized",
		http.StatusNotFound:           "unknown_station",
		http.StatusNotImplemented:     "not_supported",
		http.StatusBadGateway:         "csms_refused",
		http.StatusServiceUnavailable: "csms_unavailable",
	}
}

// request is one request of the check.
type request struct {
	name, method, path, body string

	// want is the status that the contract asks for.
	want int

	// refusable means that the CSMS may refuse the request, because the station
	// is not connected or has no transaction.
	refusable bool

	// password means that the CSMS may answer with a password that it made.
	password bool

	// hexadecimal means that such a password must be in hexadecimal form, as
	// for a station of OCPP 1.6.
	hexadecimal bool

	// withoutToken sends the request without the bearer token.
	withoutToken bool
}

func put(name, path, body string) request {
	return request{name: name, method: http.MethodPut, path: path, body: body, want: http.StatusNoContent}
}

// ask is an operation that the CSMS may refuse for a station that is not
// connected.
func ask(name, method, path, body string, want int) request {
	return request{name: name, method: method, path: path, body: body, want: want, refusable: true}
}

// secured registers the station with a password. A CSMS that makes the passwords
// itself answers with its own.
func secured(name, version, password string) request {
	req := put(name, stationPath,
		`{"ocppVersion":"`+version+`","securityProfile":1,"basicAuthPassword":"`+password+`"}`)
	req.password = true
	req.hexadecimal = version == "1.6"

	return req
}

func wrong(name, method, path, body string) request {
	return request{name: name, method: method, path: path, body: body, want: http.StatusBadRequest}
}

// requests returns the requests of the check, in order. The last one that
// registers the station is for OCPP 2.1, so the operations of OCPP 2.1 follow
// it, and the command comes before it.
func requests() []request {
	const (
		station16 = `{"ocppVersion":"1.6"}`
		post      = http.MethodPost
		accepted  = http.StatusAccepted
		done      = http.StatusNoContent
	)

	boot := stationPath + "/boot-notification"
	// A near date, because a CSMS can store dates as 32-bit seconds, up to 2038.
	expiry := time.Now().AddDate(1, 0, 0)

	return []request{
		put("Register a station of OCPP 1.6", stationPath, station16),
		put("Register it again", stationPath, station16),
		ask("Send a command (OCPP 1.6)", post, clearCache16, `{}`, accepted),
		put("Answer a BootNotification with Pending", boot, `{"status":"Pending","interval":60}`),
		put("Answer a BootNotification with Rejected", boot, `{"status":"Rejected","interval":60}`),
		put("Answer a BootNotification with Accepted", boot, `{"status":"Accepted","interval":300}`),
		secured("Set a password (OCPP 1.6)", "1.6", hexadecimal),
		put("Accept a client certificate (OCPP 1.6)", stationPath,
			`{"ocppVersion":"1.6","securityProfile":3,"serialNumber":"SN-1","organizationName":"OCTANE"}`),
		put("Provision an id token: Accepted", cardPath, `{"ocppVersion":"1.6","status":"Accepted"}`),
		put("Provision an id token: Blocked", cardPath, `{"ocppVersion":"1.6","status":"Blocked"}`),
		put("Provision an id token: Expired", cardPath, `{"ocppVersion":"1.6","status":"Expired"}`),
		put("Provision an id token: Invalid", cardPath, `{"ocppVersion":"1.6","status":"Invalid"}`),
		put("Give an id token an expiry date", cardPath,
			`{"ocppVersion":"1.6","status":"Accepted","expiryDate":"`+expiry.UTC().Format(time.RFC3339)+`"}`),
		put("Provision an id token with special characters", oddCardPath, `{"ocppVersion":"1.6","status":"Accepted"}`),
		put("Register a station of OCPP 2.0.1", stationPath, `{"ocppVersion":"2.0.1"}`),
		put("Register a station of OCPP 2.1", stationPath, `{"ocppVersion":"2.1"}`),
		secured("Set a password (OCPP 2.1)", "2.1", printable),
		put("Register it again without security", stationPath, `{"ocppVersion":"2.1"}`),
		ask("Send a command (OCPP 2.1)", post, clearCache21, `{}`, accepted),
		put("Provision an id token of OCPP 2.0.1", cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"ISO14443"}`),
		put("Provision an id token of OCPP 2.1", cardPath,
			`{"ocppVersion":"2.1","status":"Accepted","type":"ISO14443"}`),
		put("Give an id token a group (OCPP 2.0.1)", cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"ISO14443",`+
				`"groupIdToken":{"idToken":"OCTANE-GROUP","type":"Central"}}`),
		put("Give an id token an account", cardPath,
			`{"ocppVersion":"2.1","status":"Accepted","type":"ISO14443","account":{"balance":10}}`),
		ask("Limit a transaction", http.MethodPut, stationPath+"/transaction-limit", `{"maxCost":5}`, done),
		ask("Turn charging profiles off", http.MethodPut, stationPath+"/charging-profiles", `{"provide":false}`, done),
		ask("Turn charging profiles on", http.MethodPut, stationPath+"/charging-profiles", `{"provide":true}`, done),
		ask("Pay at a terminal", post, stationPath+"/payments",
			`{"evseId":1,"cardLast4Digits":"1234","limit":{"maxCost":50}}`, accepted),
		ask("Scan a QR code", post, stationPath+"/qr-code-scans", `{"evseId":1,"maxEnergy":20000}`, accepted),
	}
}

// wrongRequests returns requests that an adapter has to refuse.
func wrongRequests() []request {
	const registration = `{"ocppVersion":"1.6"}`

	boot := stationPath + "/boot-notification"

	return []request{
		wrong("Refuse a body that is not JSON", http.MethodPut, stationPath, `{"ocppVersion"`),
		wrong("Refuse a member that is not in the contract", http.MethodPut, stationPath,
			`{"ocppVersion":"1.6","color":"red"}`),
		wrong("Refuse a station without an OCPP version", http.MethodPut, stationPath, `{}`),
		wrong("Refuse an unknown BootNotification status", http.MethodPut, boot, `{"status":"Maybe","interval":60}`),
		wrong("Refuse an unknown id token status", http.MethodPut, cardPath, `{"ocppVersion":"1.6","status":"Maybe"}`),
		wrong(
			"Refuse the id token status ConcurrentTx",
			http.MethodPut,
			cardPath,
			`{"ocppVersion":"1.6","status":"ConcurrentTx"}`,
		),
		wrong("Refuse an id token without an OCPP version", http.MethodPut, cardPath, `{"status":"Accepted"}`),
		wrong("Refuse an id token of OCPP 1.6 with a type", http.MethodPut, cardPath,
			`{"ocppVersion":"1.6","status":"Accepted","type":"ISO14443"}`),
		wrong("Refuse an id token of OCPP 2.0.1 without a type", http.MethodPut, cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted"}`),
		wrong("Refuse an id token of OCPP 2.0.1 with a type of OCPP 2.1", http.MethodPut, cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"VIN"}`),
		wrong("Refuse an id token of OCPP 2.0.1 with an account", http.MethodPut, cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"ISO14443","account":{"balance":10}}`),
		wrong("Refuse an id token of OCPP 2.0.1 with 37 characters", http.MethodPut, longCardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"Central"}`),
		wrong("Refuse an id token of OCPP 2.0.1 with a slash", http.MethodPut, slashCardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"Central"}`),
		wrong("Refuse an id token with the type NoAuthorization", http.MethodPut, cardPath,
			`{"ocppVersion":"2.1","status":"Accepted","type":"NoAuthorization"}`),
		wrong("Refuse a group of an id token without a type", http.MethodPut, cardPath,
			`{"ocppVersion":"2.0.1","status":"Accepted","type":"ISO14443","groupIdToken":{"idToken":"OCTANE-GROUP"}}`),
		wrong("Refuse a group of an id token that is null", http.MethodPut, cardPath,
			`{"ocppVersion":"2.1","status":"Accepted","type":"ISO14443","groupIdToken":null}`),
		wrong("Refuse a group of an id token with a space", http.MethodPut, cardPath,
			`{"ocppVersion":"2.1","status":"Accepted","type":"ISO14443",`+
				`"groupIdToken":{"idToken":"OCTANE GROUP","type":"Central"}}`),
		wrong("Refuse a password of OCPP 1.6 that is not hexadecimal", http.MethodPut, stationPath,
			`{"ocppVersion":"1.6","securityProfile":1,"basicAuthPassword":"`+printable+`"}`),
		wrong("Refuse a password of OCPP 2.1 with 15 characters", http.MethodPut, stationPath,
			`{"ocppVersion":"2.1","securityProfile":1,"basicAuthPassword":"`+printable[1:]+`"}`),
		wrong("Refuse a password with a line feed at its end", http.MethodPut, stationPath,
			`{"ocppVersion":"2.1","securityProfile":1,"basicAuthPassword":"`+printable+`\n"}`),
		wrong("Refuse a password that is null", http.MethodPut, stationPath,
			`{"ocppVersion":"2.1","basicAuthPassword":null}`),
		wrong("Refuse a command payload that is a list", http.MethodPost, clearCache21, `[]`),
		wrong("Refuse a command without an OCPP version", http.MethodPost, commandPath+"ClearCache", `{}`),
		// The payload {} is valid for both actions, so only the version is wrong.
		wrong("Refuse a command of OCPP 1.6 for OCPP 2.0.1", http.MethodPost,
			commandPath+"GetConfiguration?ocppVersion=2.0.1", `{}`),
		wrong("Refuse a command of OCPP 2.1 for OCPP 2.0.1", http.MethodPost,
			commandPath+"ClearTariffs?ocppVersion=2.0.1", `{}`),
		{
			name: "Refuse a command for an unknown station", method: http.MethodPost, path: unknownPath, body: `{}`,
			want: http.StatusNotFound,
		},
		{
			name: "Refuse a request without the bearer token", method: http.MethodPut, path: stationPath,
			body: registration, want: http.StatusUnauthorized, withoutToken: true,
		},
	}
}
