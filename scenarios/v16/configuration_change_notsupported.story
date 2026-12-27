# Configuration change not supported.
#
# A station that does not know a configuration key answers
# ChangeConfiguration with status "NotSupported" (OCPP 1.6 section
# 5.3). The story checks that the CSMS takes that answer and goes on
# with the station: it still answers a Heartbeat.

Meta
    Name:        Configuration change not supported
    Id:          configuration_change_notsupported
    Spec-Ref:    OCPP-J 1.6 -5.3 ChangeConfiguration
    Tags:        ocpp1.6, configuration, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Parameters:  unknown_key, value
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS changes a key the station does not know
    Given the operator asks the CSMS to send ChangeConfiguration to station "CP01"
          with fields key="{unknown_key}",value="{value}"
    When  the CSMS sends ChangeConfiguration with key "{unknown_key}" and value "{value}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeConfiguration with status "NotSupported"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
