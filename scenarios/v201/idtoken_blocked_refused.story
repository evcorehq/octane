# Id token blocked refused.
#
# A driver presents an id token that the CSMS keeps as Blocked (use case
# C01). The CSMS says so in its answer, or answers Invalid (C01.FR.07).

Meta
    Name:        Id token blocked refused
    Id:          idtoken_blocked_refused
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
    And   the operator has provisioned id token "04B10CED" of type "ISO14443" with status "Blocked"

Scenario: CSMS does not accept an id token with the status Blocked
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04B10CED", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "<Blocked|Invalid>"}} within 10 seconds [C01.FR.07]

Teardown
    Disconnect station "CP01"
