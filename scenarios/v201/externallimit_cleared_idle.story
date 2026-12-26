# External charging limit released.
#
# The energy management system releases its limit (use case K13). The
# station has no transaction. It reports this to the CSMS.

Meta
    Name:        External charging limit released
    Id:          externallimit_cleared_idle
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K13 Reset / Release External Charging Limit
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, ems, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports that the limit is gone
    When  station "CP01" sends ClearedChargingLimit {"chargingLimitSource": "EMS"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
