# Monitoring level set accepted.
#
# The CSMS sets the monitoring level to severity 4 (use case N05). The
# station accepts, and reports no event with a higher severity number.

Meta
    Name:        Monitoring level set accepted
    Id:          monitoringlevel_set_accepted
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

Scenario: CSMS sets the severity that the station reports
    When  the operator asks the CSMS to send SetMonitoringLevel {"severity": 4} to station "CP01"
    Then  the CSMS sends SetMonitoringLevel {"severity": 4} to station "CP01" within 30 seconds [N05]

    When  station "CP01" answers SetMonitoringLevel {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
