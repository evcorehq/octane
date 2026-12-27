# Default charging profile for new transactions accepted.
#
# With a TxDefaultProfile the CSMS limits every new transaction on a
# connector (OCPP 1.6 sections 3.13.1 and 5.16). The CSMS sends a profile
# with an absolute schedule: it names the time from which and until which
# it is valid, and the start and the duration of its schedule. The limit is
# 6 A on every phase, the lowest current that a car can charge with.
#
# The Heartbeat at the end shows that the CSMS took the answer and goes on
# with the station.

Meta
    Name:        Default charging profile accepted
    Id:          chargingprofile_txdefault_accepted
    Spec-Ref:    OCPP-J 1.6 -5.16 SetChargingProfile, -7.8 ChargingProfile, -7.13 ChargingSchedule
    Tags:        ocpp1.6, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  connectorId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets a default profile; the station accepts it
    Given the operator asks the CSMS to send SetChargingProfile 1 with purpose "TxDefaultProfile"
          and stackLevel 0 and limit "6.0" for connector {connectorId} to station "CP01" for 3600 seconds
    When  the CSMS sends SetChargingProfile with purpose "TxDefaultProfile" and stackLevel 0
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  the charging profile of station "CP01" has an absolute schedule with limit "6.0"
    And   station "CP01" responds to SetChargingProfile with status "Accepted"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
