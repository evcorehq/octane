# Display message replace accepted.
#
# The CSMS sets a message, and then sends another one with the same id (use
# case O06). The station replaces the first message.

Meta
    Name:        Display message replace accepted
    Id:          displaymessage_replace_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -O06 Replace DisplayMessage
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

Scenario: CSMS replaces a message
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "NormalCycle", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.25 per kWh"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "NormalCycle", "state": "Idle", "message": {"format":
          "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}, "transactionId": "<none>"}} to
          station "CP01" within 30 seconds [O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "InFront", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.20 per kWh"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "InFront", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.20 per kWh"}, "transactionId": "<none>"}} to station
          "CP01" within 30 seconds [O06, O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
