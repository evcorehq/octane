# Charging profiles are not supported.
#
# The CSMS sets a default charging profile (use case K01). The station does
# not support smart charging, and answers with the CALLERROR NotSupported
# (Part 4, section 4.3).

Meta
    Name:        Charging profiles are not supported
    Id:          chargingprofile_set_notsupported
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K01 SetChargingProfile
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station without smart charging answers with an error
    When  the operator asks the CSMS to send SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5112, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<now>", "duration": 300}]}} to station "CP01"
    Then  the CSMS sends SetChargingProfile
          {"evseId": 1, "chargingProfile": {"id": 5112, "stackLevel": 0, "chargingProfilePurpose":
          "TxDefaultProfile", "chargingProfileKind": "Absolute", "chargingSchedule": [{"id": 1,
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 6.0, "numberPhases":
          3}], "startSchedule": "<any>", "duration": 300}]}} to station "CP01" within 30 seconds [K01]

    When  station "CP01" answers SetChargingProfile with error "NotSupported"

Teardown
    Disconnect station "CP01"
