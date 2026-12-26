# Charging profile with a limit at a state of charge.
#
# The CSMS sets a default charging profile with a lower limit from a state
# of charge of 80 percent (use case K01, limitAtSoC). The station accepts
# it.

Meta
    Name:        Charging profile with a limit at a state of charge
    Id:          chargingprofile_limitatsoc_accepted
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

Scenario: Station accepts a limit that starts at a state of charge
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5108, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 16.0}],
          "startSchedule": "<now>", "duration": 300, "limitAtSoC": {"soc": 80, "limit": 6.0}}]}} to station
          "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5108, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 16.0}],
          "startSchedule": "<any>", "duration": 300, "limitAtSoC": {"soc": 80, "limit": 6.0}}]}} to station
          "CP01" within 30 seconds [K01.FR.105]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5108} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5108} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
