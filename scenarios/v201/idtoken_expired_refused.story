# Id token expired refused.
#
# A driver presents an id token that the CSMS keeps as Expired (use case
# C01). The CSMS says so in its answer, or answers Invalid (C01.FR.07).

Meta
    Name:        Id token expired refused
    Id:          idtoken_expired_refused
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
    And   the operator has provisioned id token "04E1A5ED" of type "ISO14443" with status "Expired"

Scenario: CSMS does not accept an id token with the status Expired
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04E1A5ED", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "<Expired|Invalid>"}} within 10 seconds [C01.FR.07]

Teardown
    Disconnect station "CP01"
