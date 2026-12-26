# Charging Station reset with resume, no transaction.
#
# The CSMS asks the station to restart at once and to resume (use case B11,
# type ImmediateAndResume). The station has no transaction, so it only
# restarts.

Meta
    Name:        Charging Station reset with resume, no transaction
    Id:          chargingstation_reset_resume_idle
    Spec-Ref:    OCPP 2.1 Part 2 -B11 Reset - Without Ongoing Transaction
    Tags:        ocpp2.1, reset, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station without a transaction restarts
    When  the operator asks the CSMS to send Reset {"type": "ImmediateAndResume"} to station "CP01"
    Then  the CSMS sends Reset {"type": "ImmediateAndResume"} to station "CP01" within 30 seconds [B11]

    When  station "CP01" answers Reset {"status": "Accepted"}

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "RemoteReset", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends SecurityEventNotification {"type": "ResetOrReboot", "timestamp": "<now>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
