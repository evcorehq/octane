# Id token unknown refused.
#
# A driver presents an id token that the CSMS does not know (use case C01).
# The CSMS answers the AuthorizeRequest with the status Invalid or Unknown
# (C01.FR.07).

Meta
    Name:        Id token unknown refused
    Id:          idtoken_unknown_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -C01 EV Driver Authorization using RFID
    Tags:        ocpp2.0.1, ocpp2.1, authorization, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS does not accept an id token that it does not know
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04FFFFFF", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "<Invalid|Unknown>"}} within 10 seconds [C01.FR.07]

Teardown
    Disconnect station "CP01"
