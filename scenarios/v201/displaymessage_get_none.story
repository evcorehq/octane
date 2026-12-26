# Display message get none.
#
# The CSMS asks for all messages (use case O03). The station has none, and
# answers Unknown (O03.FR.06).

Meta
    Name:        Display message get none
    Id:          displaymessage_get_none
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -O03 Get All DisplayMessages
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

Scenario: Station has no messages
    When  the operator asks the CSMS to send GetDisplayMessages {"requestId": 960} to station "CP01"
    Then  the CSMS sends GetDisplayMessages
          {"requestId": "<message-request>", "id": "<none>", "priority": "<none>", "state": "<none>"} to station
          "CP01" within 30 seconds [O03]

    When  station "CP01" answers GetDisplayMessages {"status": "Unknown"}

Teardown
    Disconnect station "CP01"
