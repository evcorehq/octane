# Trigger message meter values station.
#
# The CSMS triggers MeterValuesRequest without an EVSE, so it is for all of
# them (F06.FR.01). The station sends one message for each EVSE.

Meta
    Name:        Trigger message meter values station
    Id:          triggermessage_metervalues_station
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

Scenario: CSMS asks for the meter values of every EVSE
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "MeterValues"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "MeterValues", "evse": "<none>"} to
          station "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

    When  station "CP01" sends MeterValues
          {"evseId": 1, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 10, "context":
          "Trigger", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 2, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 20, "context":
          "Trigger", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
