# Composite schedule accepted.
#
# With GetCompositeSchedule the CSMS asks a station for the schedule that
# follows from all its charging profiles (OCPP 1.6 section 5.7): the limit
# of a connector for the next seconds, in the unit of the request. The
# station answers with one period of 6 A for the whole duration.
#
# The Heartbeat at the end shows that the CSMS took the answer and goes on
# with the station.

Meta
    Name:        Composite schedule accepted
    Id:          chargingprofile_composite_accepted
    Spec-Ref:    OCPP-J 1.6 -5.7 GetCompositeSchedule, -6.22 GetCompositeSchedule.conf, -7.13 ChargingSchedule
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

Scenario: CSMS asks for the composite schedule; the station sends it
    Given the operator asks the CSMS to send GetCompositeSchedule to station "CP01"
          with fields connectorId={connectorId},duration=300,chargingRateUnit="A"
    When  the CSMS sends GetCompositeSchedule with duration 300 and chargingRateUnit "A"
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetCompositeSchedule with limit "6.0"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
