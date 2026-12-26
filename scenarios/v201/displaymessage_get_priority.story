# Display message get priority.
#
# The CSMS sets a message and then asks for the messages with the same
# priority (use case O04). The station accepts and sends them.

Meta
    Name:        Display message get priority
    Id:          displaymessage_get_priority
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -O04 Get Specific DisplayMessages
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

Scenario: CSMS asks for the messages of one priority
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "NormalCycle", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.25 per kWh"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "NormalCycle", "state": "Idle", "message": {"format":
          "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}, "transactionId": "<none>"}} to
          station "CP01" within 30 seconds [O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

    When  the operator asks the CSMS to send GetDisplayMessages
          {"requestId": 960, "priority": "NormalCycle"} to station "CP01"
    Then  the CSMS sends GetDisplayMessages
          {"requestId": "<message-request>", "id": "<none>", "priority": "NormalCycle", "state": "<none>"} to
          station "CP01" within 30 seconds [O04]

    When  station "CP01" answers GetDisplayMessages {"status": "Accepted"}

    When  station "CP01" sends NotifyDisplayMessages
          {"requestId": "<message-request>", "messageInfo": [{"id": "<message>", "priority": "NormalCycle",
          "state": "Idle", "message": {"format": "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
