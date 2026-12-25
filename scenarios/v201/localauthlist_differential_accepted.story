# Local authorization list differential accepted.
#
# The CSMS asks for the version of the list, and then sends a differential
# update with a higher version (use case D01). The station adds the id
# tokens. Each story with a list uses a higher version than the one before
# it, because a CSMS may refuse a version that is not higher than the last
# one that it sent.

Meta
    Name:        Local authorization list differential accepted
    Id:          localauthlist_differential_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -D01 Send Local Authorization List
    Tags:        ocpp2.0.1, ocpp2.1, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04D4E5F6" of type "ISO14443" with status "Accepted"

Scenario: CSMS adds id tokens to the list
    When  the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    Then  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds

    When  station "CP01" answers GetLocalListVersion {"versionNumber": 6}

    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 7, "updateType": "Differential", "localAuthorizationList": [{"idToken": {"idToken":
          "04D4E5F6", "type": "ISO14443"}, "idTokenInfo": {"status": "Accepted"}}]} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 7, "updateType": "Differential",
          "localAuthorizationList": [{"idToken": {"idToken": "04D4E5F6", "type": "ISO14443"}, "idTokenInfo":
          {"status": "Accepted"}}]} to station "CP01" within 30 seconds

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
