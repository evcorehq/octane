# Unlock of an unknown connector.
#
# A station answers UnlockConnector with status "NotSupported" when it
# does not know the connectorId (OCPP 1.6 section 7.46). The story
# checks that the CSMS takes that answer and goes on with the station:
# it still answers a Heartbeat.

Meta
    Name:        Unlock of an unknown connector
    Id:          connector_unlock_unknown
    Spec-Ref:    OCPP-J 1.6 -5.18 UnlockConnector, -7.46 UnlockStatus
    Tags:        ocpp1.6, connector, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  unknown_connectorId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks to unlock a connector the station does not have
    Given the operator asks the CSMS to send UnlockConnector to station "CP01"
          with fields connectorId={unknown_connectorId}
    When  the CSMS sends UnlockConnector with connectorId {unknown_connectorId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to UnlockConnector with status "NotSupported"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
