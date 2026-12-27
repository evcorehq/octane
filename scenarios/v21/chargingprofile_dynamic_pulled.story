# Dynamic charging profile pulled.
#
# The CSMS sets a dynamic charging profile (use case K28). The station asks
# for new values with PullDynamicScheduleUpdate. The CSMS refuses an id that
# it does not know, and gives the values for the profile that it sent
# (K28.FR.07).

Meta
    Name:        Dynamic charging profile pulled
    Id:          chargingprofile_dynamic_pulled
    Spec-Ref:    OCPP 2.1 Part 2 -K28 Dynamic charging profiles from CSMS
    Tags:        ocpp2.1, smartcharging, dynamic, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station asks for the new values of a dynamic profile
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5114, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateInterval": 30, "dynUpdateTime":
          "<now>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "A", "chargingSchedulePeriod":
          [{"startPeriod": 0, "limit": 10.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5114, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic",
          "dynUpdateInterval": 30, "dynUpdateTime": "<any>", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 10.0}, "<none>"]},
          "<none>"]}} to station "CP01" within 30 seconds [K28.FR.01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends PullDynamicScheduleUpdate {"chargingProfileId": 999999}
    Then  the CSMS answers {"status": "Rejected"} within 10 seconds [K28.FR.12]

    When  station "CP01" sends PullDynamicScheduleUpdate {"chargingProfileId": 5114}
    Then  the CSMS answers {"status": "Accepted", "scheduleUpdate": {"limit": 10}} within 10 seconds [K28.FR.07]

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5114} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5114} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
