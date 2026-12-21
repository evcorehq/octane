# Heartbeat after an idle minute.
#
# A station keeps its OCPP-J WebSocket open between messages (OCPP-J
# 1.6 section 3): the CSMS must not close the connection while the
# station is quiet, and it must answer the next message as usual.
# Heartbeat (OCPP 1.6 section 4.6) is the smallest message a station
# sends, so it is the probe here.
#
# Steps:
#   1. The station boots; the CSMS accepts it.
#   2. The station sends Heartbeat; the CSMS answers.
#   3. The station stays silent for 60 seconds on the same socket.
#   4. The station sends Heartbeat again; the CSMS answers.
#
# The story maps to no certification test case. A rig can use the
# idle minute to restart parts of the CSMS behind the socket: a pass
# shows that the socket stayed open and that traffic resumed.

Meta
    Name:        Heartbeat after an idle minute
    Id:          station_heartbeat_after_idle
    Spec-Ref:    OCPP-J 1.6 -4.6 Heartbeat
    Tags:        station, connection, heartbeat, wire-only
    Stations:    1
    Timeout:     180s
    Depends:
      - id:    station_connection_established
        scope: per-station

Background
    Given the CSMS is reachable

Scenario: CSMS answers a Heartbeat sent after a quiet minute on the same socket
    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

    When  wait 60 seconds
    And   station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds
    And   the Heartbeat response includes a currentTime in ISO-8601 format

Teardown
    Disconnect station "CP01"
