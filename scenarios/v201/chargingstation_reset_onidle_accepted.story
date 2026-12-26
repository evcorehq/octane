# Charging station reset on idle accepted.
#
# The CSMS asks the whole station to restart when it is idle (use case B11).
# No transaction is active, so the station accepts and restarts. It boots
# again and reports its connector.

Meta
    Name:        Charging station reset on idle accepted
    Id:          chargingstation_reset_onidle_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B11 Reset - Without Ongoing Transaction
    Tags:        ocpp2.0.1, ocpp2.1, reset, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station without a transaction restarts at once
    When  the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"
    Then  the CSMS sends Reset {"type": "OnIdle", "evseId": "<none>"} to station "CP01" within 30 seconds [B11]

    When  station "CP01" answers Reset {"status": "Accepted"}

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "RemoteReset", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
