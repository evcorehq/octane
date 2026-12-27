# Frequency support controlled by the CSMS.
#
# The CSMS sets a dynamic charging profile with the operation mode
# CentralFrequency (use case Q07). The setpoint is negative, so the EV
# discharges. The CSMS then sends a new limit and setpoint for the profile.

Meta
    Name:        Frequency support controlled by the CSMS
    Id:          v2x_centralfrequency_pushed
    Spec-Ref:    OCPP 2.1 Part 2 -Q07 Central V2X control for frequency support
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, dynamic, frequency, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sends new values for frequency support
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5330, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime": "<now>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "CentralFrequency", "setpoint": -6000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5330, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime":
          "<any>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod":
          [{"startPeriod": 0, "operationMode": "CentralFrequency", "setpoint": -6000.0, "limit": "<none>",
          "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit": "<none>", "dischargeLimit_L2":
          "<none>", "dischargeLimit_L3": "<none>", "setpoint_L2": "<none>", "setpoint_L3": "<none>",
          "setpointReactive": "<none>", "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"},
          "<none>"]}, "<none>"]}} to station "CP01" within 30 seconds [Q07.FR.02, Q07.FR.03]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send UpdateDynamicSchedule
          {"chargingProfileId": 5330, "scheduleUpdate": {"limit": 8000.0, "setpoint": -5000.0}} to station
          "CP01"
    Then  the CSMS sends UpdateDynamicSchedule
          {"chargingProfileId": 5330, "scheduleUpdate": {"limit": 8000.0, "setpoint": -5000.0}} to station
          "CP01" within 30 seconds [K28]

    When  station "CP01" answers UpdateDynamicSchedule {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5330} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5330} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
