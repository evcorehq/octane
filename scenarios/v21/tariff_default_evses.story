# Default tariffs of two EVSEs.
#
# The CSMS sets a default tariff with every kind of price, minimum and
# maximum, and with taxes, for all EVSEs, and then another one for EVSE 1
# (use case I07). It asks the station for its tariffs (use case I09). The
# station reports both.

Meta
    Name:        Default tariffs of two EVSEs
    Id:          tariff_default_evses
    Spec-Ref:    OCPP 2.1 Part 2 -I07 Local Cost Calculation - Set Default Tariff, -I09 Local Cost Calculation - Get Tariffs
    Tags:        ocpp2.1, tariff, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station has a default tariff for all EVSEs and another one for an EVSE
    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "all-1", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}, "reservationTime": {"prices": [{"priceMinute":
          0.02}], "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 0, "tariff": {"tariffId": "all-1", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}, "reservationTime": {"prices": [{"priceMinute":
          0.02}], "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "Accepted"}

    When  the operator asks the CSMS to send SetDefaultTariff
          {"evseId": 1, "tariff": {"tariffId": "evse-1", "currency": "EUR", "validFrom": "<now>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}, "reservationFixed": {"prices": [{"priceFixed": 1.5}],
          "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01"
    Then  the CSMS sends SetDefaultTariff
          {"evseId": 1, "tariff": {"tariffId": "evse-1", "currency": "EUR", "validFrom": "<any>", "energy":
          {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "chargingTime": {"prices":
          [{"priceMinute": 0.05}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices":
          [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices":
          [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "minCost": {"exclTax": 1.0,
          "inclTax": 1.2, "taxRates": [{"type": "VAT", "tax": 20}]}, "maxCost": {"exclTax": 50.0, "inclTax":
          60.0, "taxRates": [{"type": "VAT", "tax": 20}]}, "reservationFixed": {"prices": [{"priceFixed": 1.5}],
          "taxRates": [{"type": "VAT", "tax": 20}]}}} to station "CP01" within 30 seconds [I07]

    When  station "CP01" answers SetDefaultTariff {"status": "Accepted"}

    When  the operator asks the CSMS to send GetTariffs {"evseId": 0} to station "CP01"
    Then  the CSMS sends GetTariffs {"evseId": 0} to station "CP01" within 30 seconds [I09]

    When  station "CP01" answers GetTariffs
          {"status": "Accepted", "tariffAssignments": [{"tariffId": "all-1", "tariffKind": "DefaultTariff",
          "evseIds": [2], "validFrom": "<now>"}, {"tariffId": "evse-1", "tariffKind": "DefaultTariff",
          "evseIds": [1], "validFrom": "<now>"}]}

    When  the operator asks the CSMS to send ClearTariffs {"tariffIds": ["all-1", "evse-1"]} to station "CP01"
    Then  the CSMS sends ClearTariffs {"tariffIds": ["all-1", "evse-1"]} to station "CP01" within 30 seconds [I10]

    When  station "CP01" answers ClearTariffs
          {"clearTariffsResult": [{"tariffId": "all-1", "status": "Accepted"}, {"tariffId": "evse-1", "status":
          "Accepted"}]}

Teardown
    Disconnect station "CP01"
