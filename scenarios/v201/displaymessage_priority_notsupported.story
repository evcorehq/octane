# Display message priority not supported.
#
# The CSMS sends a message with the priority AlwaysFront (use case O01). The
# station does not support it, and answers NotSupportedPriority (O01.FR.01).

Meta
    Name:        Display message priority not supported
    Id:          displaymessage_priority_notsupported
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

Scenario: Station does not support the priority
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 950, "priority": "AlwaysFront", "state": "Idle", "message": {"format": "UTF8",
          "language": "en", "content": "Charging costs 0.25 per kWh"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": "<message>", "priority": "AlwaysFront", "state": "Idle", "message": {"format":
          "UTF8", "language": "en", "content": "Charging costs 0.25 per kWh"}, "transactionId": "<none>"}} to
          station "CP01" within 30 seconds [O01.FR.04]

    When  station "CP01" answers SetDisplayMessage {"status": "NotSupportedPriority"}

Teardown
    Disconnect station "CP01"
