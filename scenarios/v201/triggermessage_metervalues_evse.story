# Trigger message meter values EVSE.
#
# The CSMS triggers a MeterValuesRequest for one EVSE (use case F06). The
# station sends it with the context Trigger.

Meta
    Name:        Trigger message meter values EVSE
    Id:          triggermessage_metervalues_evse
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F06 Trigger Message
    Tags:        ocpp2.0.1, ocpp2.1, metervalues, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the meter values of one EVSE
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "MeterValues", "evse": {"id": 1}} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "MeterValues", "evse": {"id": 1}} to
          station "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends MeterValues
          {"evseId": 1, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 10, "context":
          "Trigger", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
