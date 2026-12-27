# Connector lock failure reported, faulted.
#
# Before it delivers energy, a station locks the cable in the connector.
# When the lock fails, the station reports the connector as Faulted with
# errorCode ConnectorLockFailure (OCPP 1.6 sections 4.9 and 7.6,
# ChargePointErrorCode), and no transaction starts.
#
# The story checks that the CSMS acknowledges such an error report:
#
#   1. The driver is authorized: Authorize gets idTagInfo.status
#      Accepted.
#   2. The station reports the connector as Preparing.
#   3. The cable is plugged in, the lock fails, and the station reports
#      the connector as Faulted with errorCode ConnectorLockFailure.
#   4. The CSMS acknowledges the status.

Meta
    Name:        Connector lock failure reported faulted
    Id:          connector_lock_faulted
    Spec-Ref:    OCPP-J 1.6 -4.1 Authorize, -4.9 StatusNotification, -7.6 ChargePointErrorCode
    Tags:        ocpp1.6, connector, status, error, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId, valid_idTag

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: Station reports a connector lock failure after authorization
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends Authorize with idTag "{valid_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Preparing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Faulted" and errorCode "ConnectorLockFailure"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Faulted"

Teardown
    Disconnect station "CP01"
