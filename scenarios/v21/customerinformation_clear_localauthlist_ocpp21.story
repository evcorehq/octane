# Customer information clear local authorization list OCPP 2.1.
#
# The CSMS asks the station to report and clear the data about the holder of
# an id token that is in the Local Authorization List (use case N10). Then
# it sends a differential update with the next version that removes the id
# token (N10.FR.02).
#
# A CSMS can refuse a list version that is not higher than the last one. So
# the versions are higher than the ones of the story for OCPP 2.0.1.

Meta
    Name:        Customer information clear local authorization list OCPP 2.1
    Id:          customerinformation_clear_localauthlist_ocpp21
    Spec-Ref:    OCPP 2.1 Part 2 -N10 Clear Customer Information, -D01 Send Local Authorization List
    Tags:        ocpp2.1, customerinformation, localauthlist, csms-initiated, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"
    And   station "CP01" is ready to answer SendLocalList {"status": "Accepted"}

Scenario: CSMS clears a customer and updates the list
    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 104, "updateType": "Full", "localAuthorizationList": [{"idToken": {"idToken":
          "04A1B2C3", "type": "ISO14443"}, "idTokenInfo": {"status": "Accepted"}}]} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 104, "updateType": "Full",
          "localAuthorizationList": [{"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "idTokenInfo":
          {"status": "Accepted"}}]} to station "CP01" within 30 seconds [D01]

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

    When  the operator asks the CSMS to send CustomerInformation
          {"requestId": 701, "report": true, "clear": true, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}} to station "CP01"
    Then  the CSMS sends CustomerInformation
          {"requestId": "<customer-request>", "report": true, "clear": true, "idToken": {"idToken": "04A1B2C3",
          "type": "ISO14443"}} to station "CP01" within 30 seconds [N10.FR.08]

    When  station "CP01" answers CustomerInformation {"status": "Accepted"}

    When  station "CP01" sends NotifyCustomerInformation
          {"data": "Id token 04A1B2C3: 3 transactions", "seqNo": 0, "generatedAt": "<now>", "requestId":
          "<customer-request>"}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send SendLocalList
          {"versionNumber": 105, "updateType": "Differential", "localAuthorizationList": [{"idToken": {"idToken":
          "04A1B2C3", "type": "ISO14443"}}]} to station "CP01"
    Then  the CSMS sends SendLocalList {"versionNumber": 105, "updateType": "Differential",
          "localAuthorizationList": [{"idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}, "idTokenInfo":
          "<none>"}]} to station "CP01" within 30 seconds [N10.FR.02]

    When  station "CP01" answers SendLocalList {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
