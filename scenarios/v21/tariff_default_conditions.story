# Default tariff with conditions.
#
# The CSMS sets a default tariff for all EVSEs, with a price of energy that
# is valid between two times of the day (use case I07). The station accepts
# it. Then the CSMS clears it.

Meta
    Name:        Default tariff with conditions
    Id:          tariff_default_conditions
    Spec-Ref:    OCPP 2.1 Part 2 -I07 Local Cost Calculation - Set Default Tariff
    Tags:        ocpp2.1, tariff, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station accepts a default tariff with a price for a part of the day
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "day-1", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}}]}}}
          to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "day-1", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}}]}}}
          to station "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearTariffs {"tariffIds": ["day-1"]} to station "CP01"
    Then  the CSMS sends ClearTariffs {"tariffIds": ["day-1"]} to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs
          {"clearTariffsResult": [{"tariffId": "day-1", "status": "Accepted"}]}

Teardown
    Disconnect station "CP01"
