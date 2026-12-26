# Monitoring level set rejected.
#
# The CSMS sets the monitoring level (use case N05). The severity is out of
# the range of the station, so it answers Rejected (N05.FR.02).

Meta
    Name:        Monitoring level set rejected
    Id:          monitoringlevel_set_rejected
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N05 Set Monitoring Level
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station does not support the severity
    When  the operator asks the CSMS to send SetMonitoringLevel {"severity": 4} to station "CP01"
    Then  the CSMS sends SetMonitoringLevel {"severity": 4} to station "CP01" within 30 seconds [N05]

    When  station "CP01" answers SetMonitoringLevel {"status": "Rejected"}

Teardown
    Disconnect station "CP01"
