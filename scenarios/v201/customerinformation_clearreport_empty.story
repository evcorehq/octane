# Customer information clear report empty.
#
# The CSMS asks the station to report and to clear the data about the holder
# of an id token (use case N10). The station has none, and says so in one
# message (N10.FR.04).

Meta
    Name:        Customer information clear report empty
    Id:          customerinformation_clearreport_empty
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N10 Clear Customer Information
    Tags:        ocpp2.0.1, ocpp2.1, customerinformation, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Station has no data to clear
    When  the operator asks the CSMS to send CustomerInformation
          {"requestId": 701, "report": true, "clear": true, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}} to station "CP01"
    Then  the CSMS sends CustomerInformation
          {"requestId": "<customer-request>", "report": true, "clear": true, "idToken": {"idToken": "04A1B2C3",
          "type": "ISO14443"}} to station "CP01" within 30 seconds [N10.FR.08]

    When  station "CP01" answers CustomerInformation {"status": "Accepted"}

    When  station "CP01" sends NotifyCustomerInformation
          {"data": "No customer data found", "seqNo": 0, "generatedAt": "<now>", "requestId":
          "<customer-request>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
