# Tariff of the driver.
#
# A driver with an own tariff presents an id token (use case I08). The CSMS
# accepts it, and gives the tariff of the driver in the same response
# (I08.FR.01).

Meta
    Name:        Tariff of the driver
    Id:          tariff_driver_received
    Spec-Ref:    OCPP 2.1 Part 2 -I08 Local Cost Calculation - Receive Driver Tariff
    Tags:        ocpp2.1, tariff, authorization, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04D0D0D0" of type "ISO14443" with status "Accepted"
          and account {"tariff": {"tariffId": "driver-1", "currency": "EUR", "energy": {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax": 20}]}, "idleTime": {"prices": [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]}, "fixedFee": {"prices": [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}}}

Scenario: CSMS gives the tariff of the driver with the authorization
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04D0D0D0", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "Accepted"}, "tariff": {"tariffId": "driver-1",
          "currency": "EUR", "energy": {"prices": [{"priceKwh": 0.25}], "taxRates": [{"type": "VAT", "tax":
          20}]}, "idleTime": {"prices": [{"priceMinute": 0.1}], "taxRates": [{"type": "VAT", "tax": 20}]},
          "fixedFee": {"prices": [{"priceFixed": 0.5}], "taxRates": [{"type": "VAT", "tax": 20}]}, "validFrom":
          "<none>"}} within 10 seconds [I08.FR.01, I08.FR.09]

Teardown
    Disconnect station "CP01"
