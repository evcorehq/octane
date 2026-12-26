# EVSE reset on idle accepted.
#
# The CSMS asks one EVSE to restart when it is idle (use case B11). The EVSE
# has no transaction, so the station accepts.

Meta
    Name:        EVSE reset on idle accepted
    Id:          evse_reset_onidle_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B11 Reset - Without Ongoing Transaction
    Tags:        ocpp2.0.1, ocpp2.1, reset, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: EVSE without a transaction restarts at once
    When  the operator asks the CSMS to send Reset {"type": "OnIdle", "evseId": 1} to station "CP01"
    Then  the CSMS sends Reset {"type": "OnIdle", "evseId": 1} to station "CP01" within 30 seconds [B11]

    When  station "CP01" answers Reset {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
