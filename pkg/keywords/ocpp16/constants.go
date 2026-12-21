// SPDX-License-Identifier: MIT

package ocpp16

const (
	actionBootNotification        = "BootNotification"
	actionCancelReservation       = "CancelReservation"
	actionChangeAvailability      = "ChangeAvailability"
	actionChangeConfiguration     = "ChangeConfiguration"
	actionClearCache              = "ClearCache"
	actionGetConfiguration        = "GetConfiguration"
	actionRemoteStartTransaction  = "RemoteStartTransaction"
	actionRemoteStopTransaction   = "RemoteStopTransaction"
	actionReserveNow              = "ReserveNow"
	actionReset                   = "Reset"
	actionStartTransaction        = "StartTransaction"
	actionStatusNotification      = "StatusNotification"
	actionUnlockConnector         = "UnlockConnector"
	configKeyStartIndex           = 0
	emptyUniqueID                 = ""
	fieldConnectorID              = "connectorId"
	fieldIDTag                    = "idTag"
	fieldStatus                   = "status"
	fieldTimestamp                = "timestamp"
	noMessageCounter              = 0
	noNumericPayloadValue         = 0
	positiveTransactionIDBoundary = 0
	statusAccepted                = "Accepted"
	statusPass                    = "PASS"
)

const stationNotConnectedFormat = "ocpp16: station %q: not connected: %w"
