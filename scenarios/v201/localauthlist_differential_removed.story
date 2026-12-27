# Local authorization list differential removed.
#
# The CSMS sends a differential update with an id token without idTokenInfo
# (D01.FR.17). The station removes that id token from its list.

Meta
    Name:        Local authorization list differential removed
    Id:          localauthlist_differential_removed
    Spec-Ref:    OCPP 2.0.1 Part 2 -D01 Send Local Authorization List
    Tags:        ocpp2.0.1, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: CSMS removes an id token from the list
    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 8, "updateType": "Differential", "localAuthorizationList": [{"idToken": {"idToken":
          "04A1B2C3", "type": "ISO14443"}}]} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 8, "updateType": "Differential",
          "localAuthorizationList": [{"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "idTokenInfo":
          "<none>"}]} to station "CP01" within 30 seconds [D01]

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
