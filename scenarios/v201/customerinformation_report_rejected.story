# Customer information report rejected.
#
# The CSMS asks for the data about the holder of an id token (use case N09),
# and the station rejects the request.

Meta
    Name:        Customer information report rejected
    Id:          customerinformation_report_rejected
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N09 Get Customer Information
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

Scenario: Station does not report customer data
    When  the operator asks the CSMS to send CustomerInformation
          {"requestId": 701, "report": true, "clear": false, "idToken": {"idToken": "04A1B2C3", "type":
          "ISO14443"}} to station "CP01"
    Then  the CSMS sends CustomerInformation
          {"requestId": "<customer-request>", "report": true, "clear": false, "idToken": {"idToken": "04A1B2C3",
          "type": "ISO14443"}} to station "CP01" within 30 seconds [N09.FR.04]

    When  station "CP01" answers CustomerInformation {"status": "Rejected"}

Teardown
    Disconnect station "CP01"
