# Prepaid card without credit.
#
# A driver presents a prepaid card with nothing on it (use case C17). The
# CSMS answers NoCredit, with a cacheExpiryDateTime of now, so that the
# station asks again the next time (C17.FR.02). The story checks only that the
# time is there.

Meta
    Name:        Prepaid card without credit
    Id:          prepaid_nocredit_refused
    Spec-Ref:    OCPP 2.1 Part 2 -C17 Authorization with prepaid card
    Tags:        ocpp2.1, authorization, prepaid, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04C0C0C1" of type "ISO14443" with status "Accepted"
          and account {"balance": 0}

Scenario: CSMS refuses a prepaid card without a balance
    When  station "CP01" sends Authorize {"idToken": {"idToken": "04C0C0C1", "type": "ISO14443"}}
    Then  the CSMS answers {"idTokenInfo": {"status": "NoCredit", "cacheExpiryDateTime": "<any>"}}
          within 10 seconds [C17.FR.02]

Teardown
    Disconnect station "CP01"
