# Charging profile cleared by criteria.
#
# The CSMS sets a default charging profile for an EVSE. It clears the
# profile by its purpose, stack level and EVSE (use case K10).

Meta
    Name:        Charging profile cleared by criteria
    Id:          chargingprofile_clear_criteria
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K10 Clear Charging Profile
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS clears the profile of a purpose and a stack level
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5106, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5106, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile
          {"chargingProfileCriteria": {"evseId": 1, "chargingProfilePurpose": "TxDefaultProfile", "stackLevel":
          0}} to station "CP01"
    Then  the CSMS sends ClearChargingProfile
          {"chargingProfileId": "<none>", "chargingProfileCriteria": {"evseId": 1, "chargingProfilePurpose":
          "TxDefaultProfile", "stackLevel": 0}} to station "CP01" within 30 seconds [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
