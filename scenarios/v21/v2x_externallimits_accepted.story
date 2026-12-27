# External limits.
#
# The CSMS sets a relative charging profile, and then a dynamic one, with
# the operation mode ExternalLimits and a limit (use case Q06). An energy
# management system controls the power of the EVSE.

Meta
    Name:        External limits
    Id:          v2x_externallimits_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -Q06 External V2X control with a charging profile from an External System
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
          {"evseId": 1, "chargingProfile": {"id": 5322, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalLimits", "limit": 3000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5322, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Relative", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalLimits", "limit": 3000.0, "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit":
          "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint": "<none>",
          "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>", "setpointReactive_L2":
          "<none>", "setpointReactive_L3": "<none>"}]}]}} to station "CP01" within 30 seconds [Q06]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5322, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime": "<now>", "chargingSchedule":
          [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "ExternalLimits", "limit": 3000.0}]}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile {"evseId": 1, "chargingProfile": {"id": 5322, "stackLevel": 0,
          "chargingProfilePurpose": "TxDefaultProfile", "chargingProfileKind": "Dynamic", "dynUpdateTime":
          "<any>", "chargingSchedule": [{"id": 1, "chargingRateUnit": "W", "chargingSchedulePeriod":
          [{"startPeriod": 0, "operationMode": "ExternalLimits", "limit": 3000.0, "limit_L2": "<none>",
          "limit_L3": "<none>", "dischargeLimit": "<none>", "dischargeLimit_L2": "<none>",
          "dischargeLimit_L3": "<none>", "setpoint": "<none>", "setpoint_L2": "<none>", "setpoint_L3":
          "<none>", "setpointReactive": "<none>", "setpointReactive_L2": "<none>", "setpointReactive_L3":
          "<none>"}, "<none>"]}, "<none>"]}} to station "CP01" within 30 seconds [Q06, K28.FR.01]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5322} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5322} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
