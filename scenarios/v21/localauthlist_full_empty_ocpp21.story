# Local authorization list full empty OCPP 2.1.
#
# The CSMS sends a full update without id tokens (use case D01). The station
# removes every id token from its list.
#
# A CSMS can refuse a list version that is not higher than the last one. So
# the versions are higher than the ones of the story for OCPP 2.0.1.

Meta
    Name:        Local authorization list full empty OCPP 2.1
    Id:          localauthlist_full_empty_ocpp21
    Spec-Ref:    OCPP 2.1 Part 2 -D01 Send Local Authorization List
    Tags:        ocpp2.1, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS clears the list
    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 111, "updateType": "Full"} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 111, "updateType": "Full",
          "localAuthorizationList": "<none>"} to station "CP01" within 30 seconds [D01]

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
