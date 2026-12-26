// SPDX-License-Identifier: MIT

package ocpp2

import (
	"encoding/json"
	"fmt"
	"strings"
)

// isQuestion reports whether action only tells a station something or asks for
// it: the cost of a running transaction, or a question about the station. A CSMS
// that sends nothing else is silent.
func isQuestion(action string) bool {
	switch action {
	case "CostUpdated", "GetBaseReport", "GetChargingProfiles", "GetDisplayMessages":
		return true
	default:
		return false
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
