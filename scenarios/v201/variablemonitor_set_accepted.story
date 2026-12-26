# Variable monitor set accepted.
#
# The CSMS sets a delta monitor with severity 8 on the variable
# AvailabilityState of EVSE 1 (use case N04). The station accepts, and gives
# the id of the monitor.

Meta
    Name:        Variable monitor set accepted
    Id:          variablemonitor_set_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N04 Set Variable Monitoring
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets a monitor on a variable
    When  the operator asks the CSMS to send SetVariableMonitoring
          {"setMonitoringData": [{"value": 1, "type": "Delta", "severity": 8, "component": {"name": "EVSE",
          "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to station "CP01"
    Then  the CSMS sends SetVariableMonitoring
          {"setMonitoringData": [{"value": 1, "type": "Delta", "severity": 8, "component": {"name": "EVSE",
          "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]} to station "CP01" within 30 seconds [N04]

    When  station "CP01" answers SetVariableMonitoring
          {"setMonitoringResult": [{"id": 71, "status": "Accepted", "type": "Delta", "severity": 8, "component":
          {"name": "EVSE", "evse": {"id": 1}}, "variable": {"name": "AvailabilityState"}}]}

Teardown
    Disconnect station "CP01"
