# External charging limit.
#
# An energy management system limits the station (use case K12). The station
# has no transaction. It reports the limit to the CSMS.

Meta
    Name:        External charging limit
    Id:          externallimit_set_notified
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K12 Set / Update External Charging Limit Without Ongoing Transaction
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, ems, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports a limit of an energy management system
    When  station "CP01" sends NotifyChargingLimit {"chargingLimit": {"chargingLimitSource": "EMS"}}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
