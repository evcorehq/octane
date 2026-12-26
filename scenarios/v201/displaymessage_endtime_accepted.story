# Display message end time accepted.
#
# The CSMS sends a message with an endDateTime (O01.FR.05). The station
# accepts, and removes the message after that time.

Meta
    Name:        Display message end time accepted
    Id:          displaymessage_endtime_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -O01 Set DisplayMessage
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

Scenario: CSMS sets a message that ends
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "NormalCycle", "state": "Idle", "endDateTime": "<now+60s>",
          "message": {"format": "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}}} to station
          "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "NormalCycle", "state": "Idle", "endDateTime": "<any>",
          "message": {"format": "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"},
          "transactionId": "<none>"}} to station "CP01" within 30 seconds [O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
