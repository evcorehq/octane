# Full local list not supported.
#
# A station without support for Local Authorization Lists answers
# SendLocalList with status "NotSupported" (OCPP 1.6 section 7.47). The
# story checks that the CSMS takes that answer.
#
# The Heartbeat at the end shows that the CSMS took the answer and goes
# on with the station.
#
# listVersion differs in each local list story and rises in their
# alphabetical order: a CSMS may refuse a version that is not higher than
# the last one it sent to the station.

Meta
    Name:        Full local list not supported
    Id:          locallist_full_notsupported
    Spec-Ref:    OCPP-J 1.6 -5.15 SendLocalList, -7.1 AuthorizationData
    Tags:        ocpp1.6, locallist, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  valid_idTag
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS sends a full list; the station does not support lists
    Given the operator asks the CSMS to send SendLocalList to station "CP01" with listVersion 5
          and updateType "Full" for idTag "{valid_idTag}"
    When  the CSMS sends SendLocalList with updateType "Full" to station "CP01" within 30 seconds
    Then  the local list update of station "CP01" has idTag "{valid_idTag}" with status "Accepted"
    And   station "CP01" responds to SendLocalList with status "NotSupported"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
