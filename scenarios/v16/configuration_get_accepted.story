# Configuration get accepted: every key.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.8 GetConfiguration
# can ask a station for its whole configuration: the GetConfiguration.req
# CALL carries no key (section 6.23), and the station answers with its
# configuration keys.
#
# Per OCPP-J 1.6 -5.8, a request without keys asks for every supported
# configuration key. OCTANE answers with one generic key entry to
# complete the exchange; what the CSMS does with the keys is out of
# scope.

Meta
    Name:        Configuration get accepted
    Id:          configuration_get_accepted
    Spec-Ref:    OCPP-J 1.6 -5.8 GetConfiguration
    Tags:        ocpp1.6, configuration, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    station_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS retrieves every configuration key; station responds
    Given the operator asks the CSMS to send GetConfiguration to station "CP01"
    When  the CSMS sends GetConfiguration with no key to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetConfiguration with 1 configuration keys

Teardown
    Disconnect station "CP01"
