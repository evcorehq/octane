# Display message clear accepted.
#
# The CSMS sets a message and then clears it with its id (use case O05). The
# station removes it.

Meta
    Name:        Display message clear accepted
    Id:          displaymessage_clear_accepted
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

Scenario: CSMS clears a message
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "NormalCycle", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.25 per kWh"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "NormalCycle", "state": "Idle", "message": {"format":
          "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}, "transactionId": "<none>"}} to
          station "CP01" within 30 seconds [O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearDisplayMessage {"id": 950} to station "CP01"
    Then  the CSMS sends ClearDisplayMessage {"id": "<message>"} to station "CP01" within 30 seconds [O05]

    When  station "CP01" answers ClearDisplayMessage {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
