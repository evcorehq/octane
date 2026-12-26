# Monitoring base set accepted.
#
# The CSMS sets the monitoring base All, then FactoryDefault, then
# HardWiredOnly (use case N03). The station accepts each of them.

Meta
    Name:        Monitoring base set accepted
    Id:          monitoringbase_set_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -N03 Set Monitoring Base
    Tags:        ocpp2.0.1, ocpp2.1, monitoring, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets each monitoring base
    When  the operator asks the CSMS to send SetMonitoringBase {"monitoringBase": "All"} to station "CP01"
    Then  the CSMS sends SetMonitoringBase {"monitoringBase": "All"} to station "CP01" within 30 seconds [N03]

    When  station "CP01" answers SetMonitoringBase {"status": "Accepted"}

    When  the operator asks the CSMS to send SetMonitoringBase
          {"monitoringBase": "FactoryDefault"} to station "CP01"
    Then  the CSMS sends SetMonitoringBase
          {"monitoringBase": "FactoryDefault"} to station "CP01" within 30 seconds [N03]

    When  station "CP01" answers SetMonitoringBase {"status": "Accepted"}

    When  the operator asks the CSMS to send SetMonitoringBase
          {"monitoringBase": "HardWiredOnly"} to station "CP01"
    Then  the CSMS sends SetMonitoringBase
          {"monitoringBase": "HardWiredOnly"} to station "CP01" within 30 seconds [N03]

    When  station "CP01" answers SetMonitoringBase {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
