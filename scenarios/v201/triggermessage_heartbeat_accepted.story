# Trigger message heartbeat accepted.
#
# The CSMS triggers a HeartbeatRequest (use case F06), and answers it with
# its current time.

Meta
    Name:        Trigger message heartbeat accepted
    Id:          triggermessage_heartbeat_accepted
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

Scenario: CSMS asks for a Heartbeat
    When  the operator asks the CSMS to send TriggerMessage {"requestedMessage": "Heartbeat"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "Heartbeat", "evse": "<none>"} to station
          "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends Heartbeat
    Then  the CSMS answers {"currentTime": "<any>"} within 10 seconds [G02.FR.03]

Teardown
    Disconnect station "CP01"
