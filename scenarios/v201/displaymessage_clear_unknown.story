# Display message clear unknown.
#
# The CSMS clears a message (use case O05). The station has no message with
# that id, and answers Unknown (O05.FR.02).

Meta
    Name:        Display message clear unknown
    Id:          displaymessage_clear_unknown
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -O05 Clear a DisplayMessage
    Tags:        ocpp2.0.1, ocpp2.1, displaymessage, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   station "CP01" is ready to answer GetDisplayMessages {"status": "Unknown"}

Scenario: CSMS clears a message that is not there
    When  the operator asks the CSMS to send ClearDisplayMessage {"id": 951} to station "CP01"
    Then  the CSMS sends ClearDisplayMessage {"id": 951} to station "CP01" within 30 seconds [O05]

    When  station "CP01" answers ClearDisplayMessage {"status": "Unknown"}

Teardown
    Disconnect station "CP01"
