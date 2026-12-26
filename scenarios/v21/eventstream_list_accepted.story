# List of the periodic event streams.
#
# The CSMS asks for the open event streams of the station (use case N12).
# The station lists two of them (N12.FR.01).

Meta
    Name:        List of the periodic event streams
    Id:          eventstream_list_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -N12 Get Periodic Event Streams
    Tags:        ocpp2.1, monitoring, eventstream, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station lists its open streams
    When  the operator asks the CSMS to send GetPeriodicEventStream to station "CP01"
    Then  the CSMS sends GetPeriodicEventStream to station "CP01" within 30 seconds [N12]

    When  station "CP01" answers GetPeriodicEventStream
          {"constantStreamData": [{"id": 2, "variableMonitoringId": 3, "params": {"interval": 10, "values":
          30}}, {"id": 3, "variableMonitoringId": 4, "params": {"interval": 10, "values": 30}}]}

Teardown
    Disconnect station "CP01"
