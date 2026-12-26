# Local authorization list version none.
#
# The CSMS asks for the version of the Local Authorization List (use case
# D02). The station has no list, so it answers 0 (D02.FR.03).

Meta
    Name:        Local authorization list version none
    Id:          localauthlist_version_none
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -D02 Get Local List Version
    Tags:        ocpp2.0.1, ocpp2.1, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station has no list
    When  the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    Then  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds [D02]

    When  station "CP01" answers GetLocalListVersion {"versionNumber": 0}

Teardown
    Disconnect station "CP01"
