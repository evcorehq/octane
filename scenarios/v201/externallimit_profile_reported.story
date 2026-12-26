# External charging limit in a report.
#
# The CSMS asks for the charging profiles of an external system (use case
# K09, purpose ChargingStationExternalConstraints). The station reports the
# profile that the energy management system set.

Meta
    Name:        External charging limit in a report
    Id:          externallimit_profile_reported
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K09 Get Charging Profiles, -K12 Set / Update External Charging Limit Without Ongoing Transaction
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, ems, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports the profile of an external system
    When  the operator asks the CSMS to send GetChargingProfiles
          {"requestId": 5240, "evseId": 0, "chargingProfile": {"chargingProfilePurpose":
          "ChargingStationExternalConstraints"}} to station "CP01"
    Then  the CSMS sends GetChargingProfiles
          {"requestId": "<profiles>", "evseId": 0, "chargingProfile": {"chargingProfilePurpose":
          "ChargingStationExternalConstraints"}} to station "CP01" within 30 seconds [K09.FR.03]

    When  station "CP01" answers GetChargingProfiles {"status": "Accepted"}

    When  station "CP01" sends ReportChargingProfiles
          {"requestId": "<profiles>", "chargingLimitSource": "EMS", "evseId": 0, "chargingProfile": [{"id": 5,
          "stackLevel": 0, "chargingProfilePurpose": "ChargingStationExternalConstraints",
          "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 16.0}], "startSchedule": "<now>", "duration":
          3600}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
