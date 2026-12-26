# Trigger message firmware status idle.
#
# The CSMS triggers a FirmwareStatusNotification request while the station
# does nothing of that kind (use case F06). The station sends the status
# Idle.

Meta
    Name:        Trigger message firmware status idle
    Id:          triggermessage_firmwarestatus_idle
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F06 Trigger Message
    Tags:        ocpp2.0.1, ocpp2.1, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for a FirmwareStatusNotification
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "FirmwareStatusNotification"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "FirmwareStatusNotification", "evse":
          "<none>"} to station "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends FirmwareStatusNotification {"status": "Idle"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
