# Priority charging profile.
#
# The CSMS sets a charging profile for priority charging, without a duration
# (use case K01, K01.FR.70). The station accepts it, and keeps it for a
# driver with priority.

Meta
    Name:        Priority charging profile
    Id:          chargingprofile_priority_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -K01 SetChargingProfile
    Tags:        ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station accepts a profile for priority charging
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5109, "stackLevel": 0, "chargingProfilePurpose":
          "PriorityCharging", "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 32.0}]}]}} to station
          "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5109, "stackLevel": 0,
          "chargingProfilePurpose": "PriorityCharging", "chargingProfileKind": "Relative", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 32.0}],
          "duration": "<none>"}]}} to station "CP01" within 30 seconds [K01.FR.72, K01.FR.73]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5109} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5109} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
