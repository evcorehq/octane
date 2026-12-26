# Local authorization list full accepted OCPP 2.1.
#
# The CSMS asks for the version of the list, and then sends a full list with
# a higher version (use case D01). The station replaces its list. Each story
# with a list uses a higher version than the one before it, because a CSMS
# may refuse a version that is not higher than the last one that it sent.
#
# A CSMS can refuse a list version that is not higher than the last one. So
# the versions are higher than the ones of the story for OCPP 2.0.1.

Meta
    Name:        Local authorization list full accepted OCPP 2.1
    Id:          localauthlist_full_accepted_ocpp21
    Spec-Ref:    OCPP 2.1 Part 2 -D01 Send Local Authorization List
    Tags:        ocpp2.1, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"
    And   the operator has provisioned id token "04D4E5F6" of type "ISO14443" with status "Accepted"

Scenario: CSMS sends a new list
    When  the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    Then  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds [D02]

    When  station "CP01" answers GetLocalListVersion {"versionNumber": 109}

    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 110, "updateType": "Full", "localAuthorizationList": [{"idToken": {"idToken":
          "04A1B2C3", "type": "ISO14443"}, "idTokenInfo": {"status": "Accepted"}}, {"idToken": {"idToken":
          "04D4E5F6", "type": "ISO14443"}, "idTokenInfo": {"status": "Accepted"}}]} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 110, "updateType": "Full",
          "localAuthorizationList": [{"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "idTokenInfo":
          {"status": "Accepted"}}, {"idToken": {"idToken": "04D4E5F6", "type": "ISO14443"}, "idTokenInfo":
          {"status": "Accepted"}}]} to station "CP01" within 30 seconds [D01]

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
