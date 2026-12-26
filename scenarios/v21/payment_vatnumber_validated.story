# VAT number validated.
#
# A driver gives a VAT number at the payment terminal of the station, for
# the receipt (use case C18, C18.FR.09). The CSMS says whether the number is
# valid. The operator gives the valid one, because a CSMS can ask the tax
# office about it. The CSMS repeats the number, and the EVSE when the station named one.

Meta
    Name:        VAT number validated
    Id:          payment_vatnumber_validated
    Spec-Ref:    OCPP 2.1 Part 2 -C18 Authorization using locally connected payment terminal
    Tags:        ocpp2.1, payment, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the run has the value "vat-number"

Scenario: CSMS validates VAT numbers
    When  station "CP01" sends VatNumberValidation {"vatNumber": "<vat-number>", "evseId": 1}
    Then  the CSMS answers {"vatNumber": "<vat-number>", "evseId": 1, "status": "Accepted"} within 10 seconds
          [C18.FR.09, C18.FR.10]

    When  station "CP01" sends VatNumberValidation {"vatNumber": "123456789", "evseId": 1}
    Then  the CSMS answers {"vatNumber": "123456789", "evseId": 1, "status": "Rejected"} within 10 seconds
          [C18.FR.09, C18.FR.10]

    When  station "CP01" sends VatNumberValidation {"vatNumber": "<vat-number>"}
    Then  the CSMS answers {"vatNumber": "<vat-number>", "evseId": "<none>", "status": "Accepted"}
          within 10 seconds [C18.FR.09]

    When  station "CP01" sends VatNumberValidation {"vatNumber": "123456789"}
    Then  the CSMS answers {"vatNumber": "123456789", "evseId": "<none>", "status": "Rejected"} within
          10 seconds [C18.FR.09]

Teardown
    Disconnect station "CP01"
