# Default tariff with a condition that is not supported.
#
# The CSMS sets a default tariff with a price of energy for the peak hours
# and one for the other hours (use case I07). The station does not support
# conditions in a tariff, so it answers ConditionNotSupported.

Meta
    Name:        Default tariff with a condition that is not supported
    Id:          tariff_default_conditionnotsupported
    Spec-Ref:    OCPP 2.1 Part 2 -I07 Local Cost Calculation - Set Default Tariff
    Tags:        ocpp2.1, tariff, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station answers ConditionNotSupported
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "peak-1", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}},
          {"priceKwh": 0.2, "conditions": {"startTimeOfDay": "20:00", "endTimeOfDay": "08:00"}}]}}} to station
          "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "peak-1", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}},
          {"priceKwh": 0.2, "conditions": {"startTimeOfDay": "20:00", "endTimeOfDay": "08:00"}}]}}} to station
          "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "ConditionNotSupported"}

Teardown
    Disconnect station "CP01"
