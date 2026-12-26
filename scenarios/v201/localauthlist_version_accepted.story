# Local authorization list version accepted.
#
# The CSMS asks for the version of the Local Authorization List (use case
# D02), and the station answers with its number.

Meta
    Name:        Local authorization list version accepted
    Id:          localauthlist_version_accepted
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

Scenario: CSMS asks for the version of the list
    When  the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    Then  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds [D02]

    When  station "CP01" answers GetLocalListVersion {"versionNumber": 7}

Teardown
    Disconnect station "CP01"
