# Station reset hard accepted.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.14 Reset sends a
# well-formed Reset.req CALL with type "Hard" to the station, and that it
# handles the station's return after the restart. The sequence under
# test:
#
#   1. The CSMS sends Reset.req with type "Hard" and the station accepts.
#   2. The station restarts: its connection closes and opens again.
#   3. The station sends BootNotification.req (section 4.2) and the CSMS
#      accepts it.
#   4. The station reports connector 0 and each connector as Available
#      (sections 3.8 and 4.9).
#
# A Hard reset asks for an immediate restart, without waiting for
# active transactions to end.
#
# OCTANE sends the frames the spec prescribes; the short wait before the
# new connection stands for the restart.

Meta
    Name:        Station reset hard accepted
    Id:          station_reset_hard_accepted
    Spec-Ref:    OCPP-J 1.6 -5.14 Reset, -4.2 BootNotification, -4.9 StatusNotification
    Tags:        ocpp1.6, station, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId
    Depends:
      - id:    station_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sends Hard reset; station accepts, restarts and boots again
    Given the operator asks the CSMS to send Reset to station "CP01"
          with fields type="Hard"
    When  the CSMS sends Reset with type "Hard" to station "CP01" within 30 seconds
    Then  station "CP01" responds to Reset with status "Accepted"

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Available"

Teardown
    Disconnect station "CP01"
