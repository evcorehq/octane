# Charging profile in local time with a random delay.
#
# The CSMS sets a default charging profile in the local time of the station,
# with a random delay of up to 60 seconds for each change (use case K01,
# useLocalTime and randomizedDelay). The station accepts it.

Meta
    Name:        Charging profile in local time with a random delay
    Id:          chargingprofile_localtime_delayed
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

Scenario: Station accepts a schedule in local time with a random delay
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5110, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300, "useLocalTime": true, "randomizedDelay": 60}]}} to
          station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5110, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300, "useLocalTime": true, "randomizedDelay": 60}]}} to
          station "CP01" within 30 seconds [K01.FR.96]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5110} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5110} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
