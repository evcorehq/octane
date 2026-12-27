# Dynamic charging profile with an update interval.
#
# The CSMS sets a dynamic charging profile that the station updates every 15
# seconds (use case Q04). The station asks for the values. The CSMS refuses
# an id that it does not know, and gives the values of the profile that it
# sent.

Meta
    Name:        Dynamic charging profile with an update interval
    Id:          v2x_dynamicprofile_pulled
    Spec-Ref:    OCPP 2.1 Part 2 -Q04 Central V2X control with dynamic CSMS setpoint
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, dynamic, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station asks for new values of a dynamic profile
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5311, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime": "<now>", "dynUpdateInterval":
          15, "chargingSchedule": [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod":
          0, "operationMode": "CentralSetpoint", "setpoint": 4000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5311, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime":
          "<any>", "dynUpdateInterval": 15, "chargingSchedule": [{"id": 1, "chargingRateUnit": "W",
          "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode": "CentralSetpoint", "setpoint":
          4000.0, "limit": "<none>", "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit": "<none>",
          "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint_L2": "<none>",
          "setpoint_L3": "<none>", "setpointReactive": "<none>", "setpointReactive_L2": "<none>",
          "setpointReactive_L3": "<none>"}, "<none>"]}, "<none>"]}} to station "CP01" within 30 seconds
          [Q03.FR.01, Q03.FR.02, K28.FR.01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  station "CP01" sends PullDynamicScheduleUpdate {"chargingProfileId": 999998}
    Then  the CSMS answers {"status": "Rejected"} within 10 seconds [K28.FR.12]

    When  station "CP01" sends PullDynamicScheduleUpdate {"chargingProfileId": 5311}
    Then  the CSMS answers {"status": "Accepted", "scheduleUpdate": {"setpoint": 4000}} within 10 seconds [K28.FR.07]

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5311} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5311} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
