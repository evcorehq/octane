# Frequency support with an aFRR signal.
#
# The CSMS sets a default charging profile with the operation mode
# LocalFrequency, a baseline and two curves (use case Q08). The station
# calculates the power from them. The CSMS then sends an aFRR signal of the
# grid operator (AFRRSignal), and the station accepts it.

Meta
    Name:        Frequency support with an aFRR signal
    Id:          v2x_localfrequency_afrr
    Spec-Ref:    OCPP 2.1 Part 2 -Q08 Local V2X control for frequency support
    Tags:        ocpp2.1, v2x, smartcharging, csms-initiated, frequency, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sends the signal of the grid operator
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5331, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "LocalFrequency", "v2xBaseline": 0, "v2xFreqWattCurve": [{"frequency": 49.5, "power": -1000},
          {"frequency": 50.0, "power": 0}, {"frequency": 50.5, "power": 1000}], "v2xSignalWattCurve":
          [{"signal": -1, "power": -5000}, {"signal": 0, "power": 0}, {"signal": 1, "power": 5000}]}],
          "startSchedule": "<now>", "duration": 3600}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5331, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "W", "chargingSchedulePeriod": [{"startPeriod": 0, "operationMode":
          "LocalFrequency", "v2xBaseline": 0, "v2xFreqWattCurve": [{"frequency": 49.5, "power": -1000},
          {"frequency": 50.0, "power": 0}, {"frequency": 50.5, "power": 1000}], "v2xSignalWattCurve":
          [{"signal": -1, "power": -5000}, {"signal": 0, "power": 0}, {"signal": 1, "power": 5000}], "limit":
          "<none>", "limit_L2": "<none>", "limit_L3": "<none>", "dischargeLimit": "<none>", "dischargeLimit_L2":
          "<none>", "dischargeLimit_L3": "<none>", "setpoint": "<none>", "setpoint_L2": "<none>", "setpoint_L3":
          "<none>", "setpointReactive": "<none>", "setpointReactive_L2": "<none>", "setpointReactive_L3":
          "<none>"}], "startSchedule": "<any>", "duration": 3600}]}} to station "CP01" within 30 seconds [Q08]

    When  station "CP01" answers SetChargingProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send AFRRSignal {"timestamp": "<now>", "signal": 1} to station "CP01"
    Then  the CSMS sends AFRRSignal {"timestamp": "<any>", "signal": 1} to station "CP01" within 30 seconds [Q08.FR.12]

    When  station "CP01" answers AFRRSignal {"status": "Accepted"}

    When  the operator asks the CSMS to send ClearChargingProfile {"chargingProfileId": 5331} to station "CP01"
    Then  the CSMS sends ClearChargingProfile {"chargingProfileId": 5331} to station "CP01" within 30 seconds
          [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
