# Default tariff cleared.
#
# The CSMS sets a default tariff and clears that tariff by its id (use case
# I10). Then it clears all tariffs. The station has none, and answers
# NoTariff.

Meta
    Name:        Default tariff cleared
    Id:          tariff_default_cleared
    Spec-Ref:    OCPP 2.1 Part 2 -I10 Local Cost Calculation - Clear Tariffs
    Tags:        ocpp2.1, tariff, csms-initiated, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS clears one tariff, and then all tariffs
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "day-2", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}}]}}}
          to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "day-2", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.4, "conditions": {"startTimeOfDay": "08:00", "endTimeOfDay": "20:00"}}]}}}
          to station "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearTariffs {"tariffIds": ["day-2"]} to station "CP01"
    Then  the CSMS sends ClearTariffs {"tariffIds": ["day-2"]} to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs
          {"clearTariffsResult": [{"tariffId": "day-2", "status": "Accepted"}]}

    When  the operator asks the CSMS to send ClearTariffs to station "CP01"
    Then  the CSMS sends ClearTariffs {"tariffIds": "<none>"} to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs {"clearTariffsResult": [{"status": "NoTariff"}]}

Teardown
    Disconnect station "CP01"
