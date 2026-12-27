# External setpoint.
#
# The CSMS sets a relative charging profile, and then a dynamic one, with
# the operation mode ExternalSetpoint and a setpoint (use case Q05). An
# energy management system controls the power of the EVSE.

Meta
    Name:        External setpoint
    Id:          v2x_externalsetpoint_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -Q05 External V2X setpoint control with a charging profile from CSMS
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, ems, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS lets an external system control the power
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5320, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalSetpoint", "setpoint": 3000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5320, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalSetpoint", "setpoint": 3000.0, "limit": "<none>", "limit_L2": "<none>", "limit_L3": "<none>",
          "dischargeLimit": "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>",
          "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>", "setpointReactive_L2":
          "<none>", "setpointReactive_L3": "<none>"}]}]}} to station "CP01" within 30 seconds [Q05]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5320, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime": "<now>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalSetpoint", "setpoint": 3000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5320, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime":
          "<any>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod":
          [{"startPeriod": 0, "operationMode": "ExternalSetpoint", "setpoint": 3000.0, "limit": "<none>",
          "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit": "<none>", "dischargeLimit_L2":
          "<none>", "dischargeLimit_L3": "<none>", "setpoint_L2": "<none>", "setpoint_L3": "<none>",
          "setpointReactive": "<none>", "setpointReactive_L2": "<none>", "setpointReactive_L3": "<none>"},
          "<none>"]}, "<none>"]}} to station "CP01" within 30 seconds [Q05, K28.FR.01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5320} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5320} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
