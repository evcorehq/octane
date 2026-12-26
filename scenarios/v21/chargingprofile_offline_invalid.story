# Charging profile with a maximum offline time.
#
# The CSMS sets a default charging profile that is not valid any more after
# the station was offline for ten minutes (use case K01, maxOfflineDuration
# and invalidAfterOfflineDuration). The station accepts it.

Meta
    Name:        Charging profile with a maximum offline time
    Id:          chargingprofile_offline_invalid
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

Scenario: Station accepts a profile that ends when it is offline for too long
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5107, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "maxOfflineDuration": 600,
          "invalidAfterOfflineDuration": true, "chargingSchedule": [{"id": 1, "chargingRateUnit": "A",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases": 3}], "startSchedule":
          "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5107, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "maxOfflineDuration": 600,
          "invalidAfterOfflineDuration": true, "chargingSchedule": [{"id": 1, "chargingRateUnit": "A",
          "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases": 3}], "startSchedule":
          "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01.FR.104]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5107} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5107} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
