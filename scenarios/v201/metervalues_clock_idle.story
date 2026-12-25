# Meter values clock idle.
#
# The station sends its meter values at fixed times of the clock while no
# transaction is active (use case J01): in MeterValues for the main meter
# and for the EVSE, and as an event of the component FiscalMetering.

Meta
    Name:        Meter values clock idle
    Id:          metervalues_clock_idle
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -J01 Sending Meter Values not related to a transaction
    Tags:        ocpp2.0.1, ocpp2.1, metervalues, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station sends clock-aligned meter values without a transaction
    When  station "CP01" sends MeterValues
          {"evseId": 0, "meterValue": [{"timestamp": "<now-20s>", "sampledValue": [{"value": 980, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 1, "meterValue": [{"timestamp": "<now-20s>", "sampledValue": [{"value": 880, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 0, "meterValue": [{"timestamp": "<now-10s>", "sampledValue": [{"value": 990, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 1, "meterValue": [{"timestamp": "<now-10s>", "sampledValue": [{"value": 890, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 0, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 1000, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends MeterValues
          {"evseId": 1, "meterValue": [{"timestamp": "<now>", "sampledValue": [{"value": 900, "context":
          "Sample.Clock", "measurand": "Energy.Active.Import.Register", "unitOfMeasure": {"unit": "Wh"}}]}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Periodic", "actualValue": "1000", "eventNotificationType": "PreconfiguredMonitor", "component":
          {"name": "FiscalMetering"}, "variable": {"name": "EnergyActiveImportRegister"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
