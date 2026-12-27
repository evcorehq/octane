# Trigger message accepted.
#
# With TriggerMessage the CSMS asks a station to send a message now
# (OCPP 1.6 section 5.17). The station answers first and then sends the
# requested message. The CSMS names the connector when the message is
# about one connector.
#
# The story asks for five messages in turn, and the CSMS takes each one:
#
#   1. MeterValues of the connector.
#   2. Heartbeat.
#   3. StatusNotification of the connector.
#   4. DiagnosticsStatusNotification. The station uploads nothing, so it
#      reports Idle (section 4.4).
#   5. FirmwareStatusNotification. The station installs nothing, so it
#      reports Idle (section 4.5).

Meta
    Name:        Trigger message accepted
    Id:          trigger_message_accepted
    Spec-Ref:    OCPP-J 1.6 -5.17 TriggerMessage, -4.4 DiagnosticsStatusNotification, -4.5 FirmwareStatusNotification
    Tags:        ocpp1.6, trigger, csms-initiated, wire-only
    Stations:    1
    Timeout:     330s
    Parameters:  connectorId, meterValue
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for five messages; the station sends each one
    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="MeterValues",connectorId={connectorId}
    When  the CSMS sends TriggerMessage with requestedMessage "MeterValues" and connectorId {connectorId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Accepted"

    When  station "CP01" sends MeterValues for connector {connectorId} with sampled value "{meterValue}"
    Then  the CSMS acknowledges MeterValues within 30 seconds

    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="Heartbeat"
    When  the CSMS sends TriggerMessage with requestedMessage "Heartbeat"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Accepted"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="StatusNotification",connectorId={connectorId}
    When  the CSMS sends TriggerMessage with requestedMessage "StatusNotification" and connectorId {connectorId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Accepted"

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="DiagnosticsStatusNotification"
    When  the CSMS sends TriggerMessage with requestedMessage "DiagnosticsStatusNotification"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Accepted"

    When  station "CP01" sends DiagnosticsStatusNotification with status "Idle"
    Then  the CSMS acknowledges DiagnosticsStatusNotification within 10 seconds

    Given the operator asks the CSMS to send TriggerMessage to station "CP01"
          with fields requestedMessage="FirmwareStatusNotification"
    When  the CSMS sends TriggerMessage with requestedMessage "FirmwareStatusNotification"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to TriggerMessage with status "Accepted"

    When  station "CP01" sends FirmwareStatusNotification with status "Idle"
    Then  the CSMS acknowledges FirmwareStatusNotification within 10 seconds

Teardown
    Disconnect station "CP01"
