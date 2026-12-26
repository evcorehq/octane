# Charging profile cleared by its id.
#
# The CSMS asks for the charging profiles of an EVSE, and the station
# reports one (use case K09). The CSMS clears that profile by its id (use
# case K10).

Meta
    Name:        Charging profile cleared by its id
    Id:          chargingprofile_clear_id
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K10 Clear Charging Profile, -K09 Get Charging Profiles
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS clears a profile that the station reported
    When  the operator asks the CSMS to send GetChargingProfiles
          {"requestId": 5201, "evseId": 1, "chargingProfile": {"chargingProfilePurpose": "TxDefaultProfile"}} to
          station "CP01"
    Then  the CSMS sends GetChargingProfiles
          {"requestId": "<profiles>", "evseId": 1, "chargingProfile": {"chargingProfilePurpose":
          "TxDefaultProfile"}} to station "CP01" within 30 seconds [K09.FR.03]

    When  station "CP01" answers GetChargingProfiles {"status": "Accepted"}

    When  station "CP01" sends ReportChargingProfiles
          {"requestId": "<profiles>", "chargingLimitSource": "CSO", "evseId": 1, "chargingProfile": [{"id":
          5105, "stackLevel": 0, "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind":
          "Absolute", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod":
          [{"startPeriod": 0, "limit": 6.0, "numberPhases": 3}], "startSchedule": "<now>", "duration": 300}]}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5105} to station "CP01"
    Then  the CSMS sends ClearChargingProfile
          {"chargingProfileId": 5105, "chargingProfileCriteria": "<none>"} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
