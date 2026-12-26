# Charging profiles of a purpose and a stack level.
#
# The CSMS asks for the profiles of one purpose and stack level on an EVSE
# (use case K09). The station accepts and reports what it has.

Meta
    Name:        Charging profiles of a purpose and a stack level
    Id:          chargingprofiles_get_purposelevel
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K09 Get Charging Profiles
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for profiles, and the station reports them
    When  the operator asks the CSMS to send GetChargingProfiles
          {"requestId": 5216, "evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxDefaultProfile",
          "stackLevel": 0}} to station "CP01"
    Then  the CSMS sends GetChargingProfiles
          {"requestId": "<profiles>", "evseId": 1, "chargingProfile": {"chargingProfilePurpose":
          "TxDefaultProfile", "stackLevel": 0, "chargingProfileId": "<none>", "chargingLimitSource": "<none>"}}
          to station "CP01" within 30 seconds [K09.FR.03]

    When  station "CP01" answers GetChargingProfiles {"status": "Accepted"}

    When  station "CP01" sends ReportChargingProfiles
          {"requestId": "<profiles>", "chargingLimitSource": "CSO", "evseId": 1, "chargingProfile": [{"id":
          5120, "stackLevel": 0, "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind":
          "Absolute", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod":
          [{"startPeriod": 0, "limit": 6.0, "numberPhases": 3}], "startSchedule": "<now>", "duration": 300}]}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
