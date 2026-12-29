// SPDX-License-Identifier: MIT

package ocpp2

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// isBackground reports whether a CSMS sends action also when no use case asks for
// it: the cost of a running transaction, a question about the station, or the
// commands with which it configures a station and reads its state after the boot,
// SetVariables and TriggerMessage. A CSMS that sends nothing else is silent.
// GetLog is a command: the station uploads a file.
func isBackground(action string) bool {
	switch action {
	case "CostUpdated", "SetVariables", "TriggerMessage":
		return true
	case "GetLog":
		return false
	default:
		return strings.HasPrefix(action, "Get")
	}
}

// fixedAnswers returns the answer to each action that a CSMS can send to a
// station, when the answer does not depend on the request.
func fixedAnswers() map[string]string {
	const (
		rejected = `{"status":"Rejected"}`
		notFound = `{"status":"NotFound"}`
		unknown  = `{"status":"Unknown"}`
	)

	return map[string]string{
		"AFRRSignal":                  rejected,
		"AdjustPeriodicEventStream":   rejected,
		"CancelReservation":           rejected,
		"CertificateSigned":           rejected,
		"ChangeAvailability":          rejected,
		"ChangeTransactionTariff":     rejected,
		"ClearCache":                  rejected,
		"ClearChargingProfile":        unknown,
		"ClearDERControl":             notFound,
		"ClearDisplayMessage":         unknown,
		"ClearTariffs":                `{"clearTariffsResult":[{"status":"NoTariff"}]}`,
		"CostUpdated":                 `{}`,
		"CustomerInformation":         rejected,
		"DataTransfer":                `{"status":"UnknownVendorId"}`,
		"DeleteCertificate":           notFound,
		"GetBaseReport":               rejected,
		"GetChargingProfiles":         `{"status":"NoProfiles"}`,
		"GetCompositeSchedule":        rejected,
		"GetDERControl":               notFound,
		"GetDisplayMessages":          unknown,
		"GetInstalledCertificateIds":  notFound,
		"GetLocalListVersion":         `{"versionNumber":0}`,
		"GetLog":                      rejected,
		"GetMonitoringReport":         `{"status":"EmptyResultSet"}`,
		"GetPeriodicEventStream":      `{}`,
		"GetReport":                   `{"status":"EmptyResultSet"}`,
		"GetTariffs":                  `{"status":"NoTariff"}`,
		"GetTransactionStatus":        `{"messagesInQueue":false}`,
		"InstallCertificate":          rejected,
		"NotifyAllowedEnergyTransfer": rejected,
		"NotifyWebPaymentStarted":     `{}`,
		"PublishFirmware":             rejected,
		"RequestBatterySwap":          rejected,
		"RequestStartTransaction":     rejected,
		"RequestStopTransaction":      rejected,
		"ReserveNow":                  rejected,
		"Reset":                       rejected,
		"SendLocalList":               `{"status":"Failed"}`,
		"SetChargingProfile":          rejected,
		"SetDERControl":               rejected,
		"SetDefaultTariff":            rejected,
		"SetDisplayMessage":           rejected,
		"SetMonitoringBase":           rejected,
		"SetMonitoringLevel":          rejected,
		"SetNetworkProfile":           rejected,
		"TriggerMessage":              rejected,
		"UnlockConnector":             `{"status":"UnknownConnector"}`,
		"UnpublishFirmware":           `{"status":"NoFirmware"}`,
		"UpdateDynamicSchedule":       rejected,
		"UpdateFirmware":              rejected,
		"UsePriorityCharging":         `{"status":"NoProfile"}`,
	}
}

// harmlessAnswer returns the answer of every station to request, a CALL of action
// that no step expects (ADR 0036). It refuses a command, and has nothing to tell
// to a question, so the station stays as it is. It returns nil for an action
// that a CSMS does not send to a station.
func harmlessAnswer(action string, request json.RawMessage) (json.RawMessage, error) {
	switch action {
	case "ClearVariableMonitoring":
		return answerEach(request, "id", "clearMonitoringResult", func(id json.RawMessage) (any, error) {
			return map[string]any{"status": "NotFound", "id": id}, nil
		})
	case "GetVariables":
		return answerEach(request, "getVariableData", "getVariableResult",
			withStatus("attributeStatus", "UnknownVariable", "component", "variable", "attributeType"))
	case "SetVariableMonitoring":
		return answerEach(request, "setMonitoringData", "setMonitoringResult",
			withStatus("status", "Rejected", "component", "variable", "type", "severity"))
	case "SetVariables":
		return answerEach(request, "setVariableData", "setVariableResult",
			withStatus("attributeStatus", "Rejected", "component", "variable", "attributeType"))
	}

	if fixed, ok := fixedAnswers()[action]; ok {
		return json.RawMessage(fixed), nil
	}

	return nil, nil
}

// keepTransaction remembers whether the transaction of event, the payload of a
// TransactionEvent of station, is ongoing.
func keepTransaction(state api.State, station string, event json.RawMessage) {
	fields, err := readObject(event)
	if err != nil {
		return // the message is valid, so this does not happen
	}

	if info, ok := fields["transactionInfo"].(map[string]any); ok {
		state.Stash(ongoingKey(station, fmt.Sprint(info["transactionId"])), fields["eventType"] != "Ended")
	}
}

// transactionStatus returns the answer of station to a GetTransactionStatus. It
// says whether the transaction is ongoing when request names one (Part 2,
// E14.FR.01 to E14.FR.06).
func transactionStatus(state api.State, station string, request json.RawMessage) (json.RawMessage, error) {
	var fields struct {
		TransactionID string `json:"transactionId"`
	}

	if err := json.Unmarshal(request, &fields); err != nil {
		return nil, fmt.Errorf("read the request: %w", err)
	}

	status := map[string]bool{"messagesInQueue": false}

	if fields.TransactionID != "" {
		key := ongoingKey(station, fields.TransactionID)
		value, _ := state.Pop(key)
		state.Stash(key, value)

		ongoing, isKnown := value.(bool)
		status["ongoingIndicator"] = isKnown && ongoing
	}

	return json.Marshal(status) //nolint:wrapcheck // the callers name the message
}

// answerEach returns a response with one result in the field to for each item in
// the field from of request.
func answerEach(
	request json.RawMessage, from, to string, result func(item json.RawMessage) (any, error),
) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(request, &fields); err != nil {
		return nil, fmt.Errorf("read the request: %w", err)
	}

	var items []json.RawMessage
	if err := json.Unmarshal(fields[from], &items); err != nil {
		return nil, fmt.Errorf("read %s: %w", from, err)
	}

	results := make([]any, 0, len(items))

	for _, item := range items {
		one, err := result(item)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", from, err)
		}

		results = append(results, one)
	}

	return json.Marshal(map[string]any{to: results}) //nolint:wrapcheck // the callers name the message
}

// withStatus returns a function that makes the result of an item: its fields of
// the names copied, and status in the field statusField.
func withStatus(statusField, status string, copied ...string) func(json.RawMessage) (any, error) {
	return func(item json.RawMessage) (any, error) {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(item, &fields); err != nil {
			return nil, err //nolint:wrapcheck // answerEach names the field
		}

		result := map[string]any{statusField: status}

		for _, name := range copied {
			if value, ok := fields[name]; ok {
				result[name] = value
			}
		}

		return result, nil
	}
}

// nameAnswered adds to err the CALLs that the station answered while it waited.
func nameAnswered(err error, answered []string) error {
	if len(answered) == 0 {
		return err
	}

	return fmt.Errorf("%w; the CSMS sent only: %s", err, strings.Join(answered, ", "))
}
