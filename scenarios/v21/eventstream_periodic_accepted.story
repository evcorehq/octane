# Periodic event stream.
#
# The CSMS sets a periodic monitor with an event stream (use case N11). The
# station opens the stream, and the CSMS accepts it (N11.FR.06). The station
# sends the values with NotifyPeriodicEventStream, a SEND message, so the
# CSMS answers nothing. The CSMS changes the rate of the stream (N14.FR.01),
# and the station closes it at the end (N13.FR.01).

Meta
    Name:        Periodic event stream
    Id:          eventstream_periodic_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -N11 Set Frequent Periodic Variable Monitoring, -N13 Close Periodic Event Streams, -N14 Adjust Periodic Event Streams
    Tags:        ocpp2.1, monitoring, eventstream, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station sends the values of a monitor in a stream
    When  the operator asks the CSMS to send SetVariableMonitoring
          {"setMonitoringData": [{"type": "Periodic", "severity": 8, "value": 5, "periodicEventStream":
          {"interval": 5, "values": 10}, "component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name":
          "Power"}}]} to station "CP01"
    Then  the CSMS sends SetVariableMonitoring
          {"setMonitoringData": [{"type": "Periodic", "severity": 8, "value": 5, "periodicEventStream":
          {"interval": 5, "values": 10}, "component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name":
          "Power"}}]} to station "CP01" within 30 seconds [N11.FR.09]

    When  station "CP01" answers SetVariableMonitoring
          {"setMonitoringResult": [{"id": 91, "status": "Accepted", "type": "Periodic", "severity": 8,
          "component": {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "Power"}}]}

    When  station "CP01" sends OpenPeriodicEventStream
          {"constantStreamData": {"id": 2, "variableMonitoringId": 91, "params": {"interval": 5, "values": 10}}}
    Then  the CSMS answers {"status": "Accepted"} within 10 seconds [N11.FR.06]

    When  station "CP01" sends NotifyPeriodicEventStream
          {"id": 2, "pending": 0, "basetime": "<now>", "data": [{"t": 0, "v": "7000"}, {"t": 5, "v": "7010"}]}
    Then  the CSMS sends nothing to station "CP01" for 5 seconds [N15.FR.02]

    When  the operator asks the CSMS to send AdjustPeriodicEventStream
          {"id": 2, "params": {"interval": 10, "values": 20}} to station "CP01"
    Then  the CSMS sends AdjustPeriodicEventStream
          {"id": 2, "params": {"interval": 10, "values": 20}} to station "CP01" within 30 seconds [N14.FR.01]

    When  station "CP01" answers AdjustPeriodicEventStream {"status": "Accepted"}

    When  station "CP01" sends NotifyPeriodicEventStream
          {"id": 2, "pending": 0, "basetime": "<now>", "data": [{"t": 0, "v": "7020"}, {"t": 10, "v": "6990"}]}
    Then  the CSMS sends nothing to station "CP01" for 5 seconds [N15.FR.02]

    When  station "CP01" sends ClosePeriodicEventStream {"id": 2}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send ClearVariableMonitoring {"id": [91]} to station "CP01"
    Then  the CSMS sends ClearVariableMonitoring {"id": [91]} to station "CP01" within 30 seconds [N06]

    When  station "CP01" answers ClearVariableMonitoring
          {"clearMonitoringResult": [{"id": 91, "status": "Accepted"}]}

Teardown
    Disconnect station "CP01"
