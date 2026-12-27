# Dynamic charging profile updated by the CSMS.
#
# The CSMS sets a dynamic charging profile (use case Q04). It sends new
# limits for it twice, without a new profile, and then clears the profile by
# its id.

Meta
    Name:        Dynamic charging profile updated by the CSMS
    Id:          v2x_dynamicprofile_pushed
    Spec-Ref:    OCPP 2.1 Part 2 -Q04 Central V2X control with dynamic CSMS setpoint
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, dynamic, wire-only
    Stations:    1
    Timeout:     240s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sends new values for a dynamic profile
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5310, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime": "<now>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "limit":
          6000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5310, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime":
          "<any>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod":
          [{"startPeriod": 0, "limit": 6000.0, "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit":
          "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint": "<none>",
          "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>",
          "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"}, "<none>"]}, "<none>"]}} to
          station "CP01" within 30 seconds [K28.FR.01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send UpdateDynamicSchedule
          {"chargingProfileId": 5310, "scheduleUpdate": {"limit": 7000.0}} to station "CP01"
    Then  the CSMS sends UpdateDynamicSchedule
          {"chargingProfileId": 5310, "scheduleUpdate": {"limit": 7000.0}} to station "CP01" within 30 seconds [K28]

    When  station "CP01" answers UpdateDynamicSchedule {"status": "Accepted"}

    When  the operator asks the CSMS to send UpdateDynamicSchedule
          {"chargingProfileId": 5310, "scheduleUpdate": {"limit": 5000.0}} to station "CP01"
    Then  the CSMS sends UpdateDynamicSchedule
          {"chargingProfileId": 5310, "scheduleUpdate": {"limit": 5000.0}} to station "CP01" within 30 seconds [K28]

    When  station "CP01" answers UpdateDynamicSchedule {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5310} to station "CP01"
    Then  the CSMS sends ClearChargingProfile
          {"chargingProfileId": 5310, "chargingProfileCriteria": "<none>"} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
