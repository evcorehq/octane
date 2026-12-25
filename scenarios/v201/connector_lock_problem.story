# Connector lock problem.
#
# The lock that keeps the cable in the connector fails (use case G05). The
# station reports it as an event of the component ConnectorPlugRetentionLock
# (G05.FR.03).

Meta
    Name:        Connector lock problem
    Id:          connector_lock_problem
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -G05 Lock Failure
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports that a connector lock does not work
    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "true", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "ConnectorPlugRetentionLock", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "Problem"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
