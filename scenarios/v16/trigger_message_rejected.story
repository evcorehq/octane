# Trigger message rejected.
#
# A station decides whether it sends the message that a TriggerMessage
# asks for. With status "Rejected" it says that it will not (OCPP 1.6
# sections 5.17 and 7.44). The story checks that the CSMS takes that
# answer and goes on with the station: it still answers a Heartbeat.

Meta
    Name:        Trigger message rejected
    Id:          trigger_message_rejected
    Spec-Ref:    OCPP-J 1.6 -5.17 TriggerMessage
    Tags:        ocpp1.6, trigger, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  connectorId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for meter values; the station rejects
    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="MeterValues",connectorId={connectorId}
    When  the CSMS sends TriggerMessage with requestedMessage "MeterValues" and connectorId {connectorId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Rejected"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
