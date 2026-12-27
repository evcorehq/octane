# Configuration change rejected.
#
# A station answers ChangeConfiguration with status "Rejected" when it
# knows the key but does not set the value (OCPP 1.6 section 5.3). Here
# the value is a negative number of seconds for
# MeterValueSampleInterval (section 9.1.19). The story checks that the
# CSMS takes that answer and goes on with the station: it still answers
# a Heartbeat.

Meta
    Name:        Configuration change rejected
    Id:          configuration_change_rejected
    Spec-Ref:    OCPP-J 1.6 -5.3 ChangeConfiguration
    Tags:        ocpp1.6, configuration, csms-initiated, wire-only
    Stations:    1
    Timeout:     150s
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets a key to an invalid value
    Given the operator asks the CSMS to send ChangeConfiguration to station "CP01"
          with fields key="MeterValueSampleInterval",value="-1"
    When  the CSMS sends ChangeConfiguration with key "MeterValueSampleInterval" and value "-1"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeConfiguration with status "Rejected"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    Disconnect station "CP01"
