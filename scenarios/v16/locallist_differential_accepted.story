# Differential local list accepted.
#
# SendLocalList with updateType Differential changes the list that the
# station has (OCPP 1.6 section 5.15). An entry with an idTagInfo adds
# the idTag or replaces its entry (section 7.1). The sequence under test:
#
#   1. The CSMS sends a full list with one idTag, version 1.
#   2. The CSMS sends a differential update that adds a second idTag.
#      The update holds that idTag only, with its idTagInfo, and its
#      listVersion is higher than that of the full list, because it is the
#      version of the list after the update (section 6.41).
#   3. The station accepts both.
#
# The Heartbeat at the end shows that the CSMS took the answer and goes
# on with the station.
#
# listVersion differs in each local list story and rises in their
# alphabetical order: a CSMS may refuse a version that is not higher than
# the last one it sent to the station.

Meta
    Name:        Differential local list accepted
    Id:          locallist_differential_accepted
    Spec-Ref:    OCPP-J 1.6 -5.15 SendLocalList, -7.1 AuthorizationData
    Tags:        ocpp1.6, locallist, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  valid_idTag, member_idTag
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"
    And   the operator has provisioned id token "{member_idTag}" with status "Accepted"

Scenario: CSMS adds an idTag to the list of the station
    Given the operator asks the CSMS to send SendLocalList to station "CP01" with listVersion 1
          and updateType "Full" for idTag "{valid_idTag}"
    When  the CSMS sends SendLocalList with updateType "Full" to station "CP01" within 30 seconds
    Then  the local list update of station "CP01" has idTag "{valid_idTag}" with status "Accepted"
    And   station "CP01" responds to SendLocalList with status "Accepted"

    Given the operator asks the CSMS to send SendLocalList to station "CP01" with listVersion 2
          and updateType "Differential" for idTag "{member_idTag}"
    When  the CSMS sends SendLocalList with updateType "Differential" to station "CP01" within 30 seconds
    Then  the local list update of station "CP01" has only idTag "{member_idTag}" with status "Accepted"
    And   the listVersion of the local list update of station "CP01" is higher than before
    And   station "CP01" responds to SendLocalList with status "Accepted"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
