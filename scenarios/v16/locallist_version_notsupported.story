# Local list version without local list support.
#
# A station that does not support Local Authorization Lists answers
# GetLocalListVersion with listVersion -1 (OCPP 1.6 section 5.10).
#
# The Heartbeat at the end shows that the CSMS took the answer and goes
# on with the station.

Meta
    Name:        Local list version without local list support
    Id:          locallist_version_notsupported
    Spec-Ref:    OCPP-J 1.6 -5.10 GetLocalListVersion
    Tags:        ocpp1.6, locallist, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks for the list version; the station has no list support
    Given the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    When  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetLocalListVersion with listVersion -1

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
