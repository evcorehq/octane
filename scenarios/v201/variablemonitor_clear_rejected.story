# Variable monitor clear rejected.
#
# The CSMS clears a monitor that the station has in its firmware (use case
# N06). The station cannot clear it, and answers Rejected (N06.FR.03).

Meta
    Name:        Variable monitor clear rejected
    Id:          variablemonitor_clear_rejected
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N06 Clear / Remove Monitoring
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station keeps a monitor that cannot be cleared
    When  the operator asks the CSMS to send ClearVariableMonitoring {"id": [71]} to station "CP01"
    Then  the CSMS sends ClearVariableMonitoring {"id": [71]} to station "CP01" within 30 seconds [N06]

    When  station "CP01" answers ClearVariableMonitoring
          {"clearMonitoringResult": [{"id": 71, "status": "Rejected"}]}

Teardown
    Disconnect station "CP01"
