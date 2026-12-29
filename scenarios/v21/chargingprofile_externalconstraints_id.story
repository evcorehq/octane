# Ids of profiles above the ones of an external system.
#
# An energy management system next to the station uses the profile ids up to
# MaxExternalConstraintsId (use case K23). The CSMS sets that maximum, and
# uses only higher ids for its own profiles (K01.FR.80), also after it
# changes the maximum. At the end the CSMS sets the first maximum again, so
# that its next profiles can have low ids.

Meta
    Name:        Ids of profiles above the ones of an external system
    Id:          chargingprofile_externalconstraints_id
    Spec-Ref:    OCPP 2.1 Part 2 -K23 Smart Charging with EMS connected to Charging Stations, -K01 SetChargingProfile
    Tags:        ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     300s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS uses profile ids above the maximum of the external system
    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeValue": "10"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"},
          "variable": {"name": "MaxExternalConstraintsId"}, "attributeType": "<none|Actual>",
          "attributeValue": "10"}]} to station "CP01" within 30 seconds [K23]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeStatus": "Accepted"}]}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5113, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5113, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01.FR.80]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5113} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5113} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeValue": "2147400000"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"},
          "variable": {"name": "MaxExternalConstraintsId"}, "attributeType": "<none|Actual>",
          "attributeValue": "2147400000"}]} to station "CP01" within 30 seconds [K23]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeStatus": "Accepted"}]}

    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 2147400001, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 2,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 2147400001, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 2,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01.FR.80]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile
          {"chargingProfileId": 2147400001} to station "CP01"
    Then  the CSMS sends ClearChargingProfile
          {"chargingProfileId": 2147400001} to station "CP01" within 30 seconds [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeValue": "10"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "SmartChargingCtrlr"},
          "variable": {"name": "MaxExternalConstraintsId"}, "attributeType": "<none|Actual>",
          "attributeValue": "10"}]} to station "CP01" within 30 seconds [K23]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "SmartChargingCtrlr"}, "variable": {"name":
          "MaxExternalConstraintsId"}, "attributeStatus": "Accepted"}]}

Teardown
    Disconnect station "CP01"
