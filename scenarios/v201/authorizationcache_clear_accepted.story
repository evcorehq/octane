# Authorization cache clear accepted.
#
# The CSMS asks the station to clear its Authorization Cache (use case C11).
# The station clears it and accepts.

Meta
    Name:        Authorization cache clear accepted
    Id:          authorizationcache_clear_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -C11 Clear Authorization Data in Authorization Cache
    Tags:        ocpp2.0.1, ocpp2.1, authorization, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station answers Accepted to ClearCache
    When  the operator asks the CSMS to send ClearCache to station "CP01"
    Then  the CSMS sends ClearCache to station "CP01" within 30 seconds [C11]

    When  station "CP01" answers ClearCache {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
