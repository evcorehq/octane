# Connector unlock not supported.
#
# A station with a cable fixed to the connector cannot release it. When
# the CSMS sends UnlockConnector for such a connector, the station
# answers with status NotSupported (OCPP 1.6 sections 5.18 and 7.46,
# UnlockStatus).
#
# The story checks that the CSMS sends a well-formed UnlockConnector
# request and takes the NotSupported answer without a protocol error.
# How the CSMS shows the answer to the operator is out of OCTANE's
# wire-only scope.

Meta
    Name:        Connector unlock not supported
    Id:          connector_unlock_notsupported
    Spec-Ref:    OCPP-J 1.6 -5.18 UnlockConnector
    Tags:        ocpp1.6, connector, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: CSMS asks to unlock a fixed-cable connector; station answers NotSupported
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

    Given the operator asks the CSMS to send UnlockConnector to station "CP01"
          with fields connectorId={connectorId}
    When  the CSMS sends UnlockConnector with connectorId {connectorId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to UnlockConnector with status "NotSupported"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
