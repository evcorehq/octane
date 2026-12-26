# Two charging profiles.
#
# The CSMS sets a default charging profile for the transactions, and a
# maximum for the whole station, with another id (use case K01). The station
# accepts both.

Meta
    Name:        Two charging profiles
    Id:          chargingprofile_multiple_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K01 SetChargingProfile
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station accepts a default profile and a maximum for the station
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5150, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5150, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 0, "chargingProfile": {"id": 5151, "stackLevel": 0, "chargingProfilePurpose":
          "ChargingStationMaxProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 8.0}],
          "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 0, "chargingProfile": {"id": 5151, "stackLevel": 0, "chargingProfilePurpose":
          "ChargingStationMaxProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 8.0}],
          "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5150} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5150} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5151} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5151} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
