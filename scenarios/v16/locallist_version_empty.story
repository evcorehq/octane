# Local list version of an empty list.
#
# The CSMS asks for the version of the Local Authorization List with
# GetLocalListVersion. A station with an empty list answers with
# listVersion 0 (OCPP 1.6 section 5.10).
#
# The Heartbeat at the end shows that the CSMS took the answer and goes
# on with the station.

Meta
    Name:        Local list version of an empty list
    Id:          locallist_version_empty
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

Scenario: CSMS asks for the list version; the list is empty
    Given the operator asks the CSMS to send GetLocalListVersion to station "CP01"
    When  the CSMS sends GetLocalListVersion to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetLocalListVersion with listVersion 0

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
