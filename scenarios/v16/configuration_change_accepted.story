# Configuration change accepted.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.3 ChangeConfiguration
# sends a well-formed ChangeConfiguration.req CALL with the expected key
# and value to the station and that the station can respond with status
# "Accepted".
#
# This is a CSMS-initiated sequence. OCTANE validates the wire exchange
# only; whether the station actually applies the configuration change is
# out of scope.

Meta
    Name:        Configuration change accepted
    Id:          configuration_change_accepted
    Spec-Ref:    OCPP-J 1.6 -5.3 ChangeConfiguration
    Tags:        ocpp1.6, configuration, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  key, value
    Depends:
      - id:    station_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS changes a configuration parameter; station accepts
    Given the operator asks the CSMS to send ChangeConfiguration to station "CP01"
          with fields key="{key}",value="{value}"
    When  the CSMS sends ChangeConfiguration with key "{key}"
          and value "{value}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeConfiguration with status "Accepted"

Teardown
    Disconnect station "CP01"
