# Local load balancing.
#
# The CSMS sets the thresholds and the offsets for local load balancing in
# the device model (use case Q09). Then it sets a default charging profile
# with the operation mode LocalLoadBalancing. The station controls the power
# on its own.

Meta
    Name:        Local load balancing
    Id:          v2x_localloadbalancing_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -Q09 Local V2X control for load balancing
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, devicemodel, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets the thresholds and the operation mode
    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable":
          {"name": "V2XLocalLoadBalancing", "instance": "UpperThreshold"}, "attributeValue": "2000"},
          {"component": {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name":
          "V2XLocalLoadBalancing", "instance": "LowerThreshold"}, "attributeValue": "-1000"}, {"component":
          {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing",
          "instance": "UpperOffset"}, "attributeValue": "200"}, {"component": {"name": "V2XChargingCtrlr",
          "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing", "instance": "LowerOffset"},
          "attributeValue": "0"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "V2XChargingCtrlr", "evse":
          {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing", "instance": "UpperThreshold"},
          "attributeType": "<none|Actual>", "attributeValue": "2000"}, {"component": {"name":
          "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing", "instance":
          "LowerThreshold"}, "attributeType": "<none|Actual>", "attributeValue": "-1000"}, {"component":
          {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing",
          "instance": "UpperOffset"}, "attributeType": "<none|Actual>", "attributeValue": "200"},
          {"component": {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name":
          "V2XLocalLoadBalancing", "instance": "LowerOffset"}, "attributeType": "<none|Actual>",
          "attributeValue": "0"}]} to station "CP01" within 30 seconds [Q09]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable":
          {"name": "V2XLocalLoadBalancing", "instance": "UpperThreshold"}, "attributeStatus": "Accepted"},
          {"component": {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name":
          "V2XLocalLoadBalancing", "instance": "LowerThreshold"}, "attributeStatus": "Accepted"}, {"component":
          {"name": "V2XChargingCtrlr", "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing",
          "instance": "UpperOffset"}, "attributeStatus": "Accepted"}, {"component": {"name": "V2XChargingCtrlr",
          "evse": {"id": 1}}, "variable": {"name": "V2XLocalLoadBalancing", "instance": "LowerOffset"},
          "attributeStatus": "Accepted"}]}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5340, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "LocalLoadBalancing"}], "startSchedule": "<now>", "duration": 3600}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5340, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "LocalLoadBalancing", "limit": "<none>", "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit":
          "<none>", "dischargeLimit_L2": "<none>", "dischargeLimit_L3": "<none>", "setpoint": "<none>",
          "setpoint_L2": "<none>", "setpoint_L3": "<none>", "setpointReactive": "<none>", "setpointReactive_L2":
          "<none>", "setpointReactive_L3": "<none>"}], "startSchedule": "<any>", "duration": 3600}]}} to station
          "CP01" within 30 seconds [Q09]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5340} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5340} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
