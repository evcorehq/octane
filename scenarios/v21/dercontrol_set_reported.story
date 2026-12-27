# DER control settings.
#
# The CSMS clears the DER controls of the station, and sets a default
# frequency droop, a scheduled frequency-watt curve and the values for the
# return to service (use case R04). Then it asks for them: the default ones,
# the others, one type that the station does not have, and one control by
# its id. The station reports each control that it has.
#
# The values for the return to service (EnterService) exist only as a
# default control, so the CSMS sends them with isDefault true (R04.FR.14).

Meta
    Name:        DER control settings
    Id:          dercontrol_set_reported
    Spec-Ref:    OCPP 2.1 Part 2 -R04 Configure DER control settings at Charging Station
    Tags:        ocpp2.1, der, csms-initiated, wire-only
    Stations:    1
    Timeout:     420s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets, reads and clears the DER controls
    When  the operator asks the CSMS to send ClearDERControl {"isDefault": true} to station "CP01"
    Then  the CSMS sends ClearDERControl {"isDefault": true} to station "CP01" within 30 seconds [R04]

    When  station "CP01" answers ClearDERControl {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearDERControl {"isDefault": false} to station "CP01"
    Then  the CSMS sends ClearDERControl {"isDefault": false} to station "CP01" within 30 seconds [R04]

    When  station "CP01" answers ClearDERControl {"status": "Accepted"}

    When  the operator asks the CSMS to send SetDERControl
          {"isDefault": true, "controlId": "freqdroop_1", "controlType": "FreqDroop", "freqDroop": {"priority":
          6, "overFreq": 50.5, "underFreq": 49.5, "overDroop": 0.05, "underDroop": 0.05, "responseTime": 10}} to
          station "CP01"
    Then  the CSMS sends SetDERControl {"isDefault": true, "controlId": "freqdroop_1", "controlType":
          "FreqDroop", "freqDroop": {"priority": 6, "overFreq": 50.5, "underFreq": 49.5, "overDroop": 0.05,
          "underDroop": 0.05, "responseTime": 10, "startTime": "<none>", "duration": "<none>"}, "curve":
          "<none>", "enterService": "<none>", "fixedPFAbsorb": "<none>", "fixedPFInject": "<none>", "fixedVar":
          "<none>", "gradient": "<none>", "limitMaxDischarge": "<none>"} to station "CP01" within 30 seconds
          [R04.FR.12, R04.FR.16]

    When  station "CP01" answers SetDERControl {"status": "Accepted"}

    When  the operator asks the CSMS to send SetDERControl
          {"isDefault": false, "controlId": "freqwatt_1", "controlType": "FreqWatt", "curve": {"curveData":
          [{"x": 49, "y": 75}, {"x": 49.5, "y": 90}, {"x": 50.5, "y": 100}, {"x": 51, "y": 100}], "priority": 4,
          "yUnit": "PctMaxW", "startTime": "<now>", "duration": 900}} to station "CP01"
    Then  the CSMS sends SetDERControl {"isDefault": false, "controlId": "freqwatt_1", "controlType":
          "FreqWatt", "curve": {"curveData": [{"x": 49, "y": 75}, {"x": 49.5, "y": 90}, {"x": 50.5, "y": 100},
          {"x": 51, "y": 100}], "priority": 4, "yUnit": "PctMaxW", "startTime": "<any>", "duration": 900},
          "freqDroop": "<none>", "enterService": "<none>", "fixedPFAbsorb": "<none>", "fixedPFInject": "<none>",
          "fixedVar": "<none>", "gradient": "<none>", "limitMaxDischarge": "<none>"} to station "CP01" within 30
          seconds [R04.FR.16]

    When  station "CP01" answers SetDERControl {"status": "Accepted"}

    When  the operator asks the CSMS to send SetDERControl
          {"isDefault": true, "controlId": "enterservice_1", "controlType": "EnterService", "enterService":
          {"priority": 1, "highVoltage": 250, "lowVoltage": 210, "highFreq": 50.5, "lowFreq": 49.5}} to station
          "CP01"
    Then  the CSMS sends SetDERControl {"isDefault": true, "controlId": "enterservice_1", "controlType":
          "EnterService", "enterService": {"priority": 1, "highVoltage": 250, "lowVoltage": 210, "highFreq":
          50.5, "lowFreq": 49.5}, "curve": "<none>", "freqDroop": "<none>", "fixedPFAbsorb": "<none>",
          "fixedPFInject": "<none>", "fixedVar": "<none>", "gradient": "<none>", "limitMaxDischarge": "<none>"}
          to station "CP01" within 30 seconds [R04.FR.14, R04.FR.16]

    When  station "CP01" answers SetDERControl {"status": "Accepted"}

    When  the operator asks the CSMS to send GetDERControl
          {"requestId": 5400, "isDefault": true} to station "CP01"
    Then  the CSMS sends GetDERControl {"requestId": "<default-controls>", "isDefault": true} to
          station "CP01" within 30 seconds [R04]

    When  station "CP01" answers GetDERControl {"status": "Accepted"}

    When  station "CP01" sends ReportDERControl
          {"requestId": "<default-controls>", "enterService": [{"id": "enterservice_1", "enterService":
          {"priority": 1, "highVoltage": 250, "lowVoltage": 210, "highFreq": 50.5, "lowFreq": 49.5}}],
          "freqDroop": [{"id": "freqdroop_1", "isDefault": true, "isSuperseded": false, "freqDroop":
          {"priority": 6, "overFreq": 50.5, "underFreq": 49.5, "overDroop": 0.05, "underDroop": 0.05,
          "responseTime": 10}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send GetDERControl
          {"requestId": 5400, "isDefault": false} to station "CP01"
    Then  the CSMS sends GetDERControl {"requestId": "<other-controls>", "isDefault": false} to
          station "CP01" within 30 seconds [R04]

    When  station "CP01" answers GetDERControl {"status": "Accepted"}

    When  station "CP01" sends ReportDERControl
          {"requestId": "<other-controls>", "curve": [{"id": "freqwatt_1", "curveType": "FreqWatt", "isDefault":
          false, "isSuperseded": false, "curve": {"curveData": [{"x": 49, "y": 75}, {"x": 49.5, "y": 90}, {"x":
          50.5, "y": 100}, {"x": 51, "y": 100}], "priority": 4, "yUnit": "PctMaxW", "startTime": "<now>",
          "duration": 900}}]}
    Then  the CSMS answers within 10 seconds

    When  the operator asks the CSMS to send GetDERControl
          {"requestId": 5400, "controlType": "VoltVar"} to station "CP01"
    Then  the CSMS sends GetDERControl {"requestId": "<no-controls>", "controlType": "VoltVar"} to
          station "CP01" within 30 seconds [R04]

    When  station "CP01" answers GetDERControl {"status": "NotFound"}

    When  the operator asks the CSMS to send GetDERControl
          {"requestId": 5400, "controlId": "freqwatt_1"} to station "CP01"
    Then  the CSMS sends GetDERControl {"requestId": "<one-control>", "controlId": "freqwatt_1"} to
          station "CP01" within 30 seconds [R04]

    When  station "CP01" answers GetDERControl {"status": "Accepted"}

    When  station "CP01" sends ReportDERControl
          {"requestId": "<one-control>", "curve": [{"id": "freqwatt_1", "curveType": "FreqWatt", "isDefault":
          false, "isSuperseded": false, "curve": {"curveData": [{"x": 49, "y": 75}, {"x": 49.5, "y": 90}, {"x":
          50.5, "y": 100}, {"x": 51, "y": 100}], "priority": 4, "yUnit": "PctMaxW", "startTime": "<now>",
          "duration": 900}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
