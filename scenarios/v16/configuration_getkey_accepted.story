# Configuration get accepted: one named key.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.8 GetConfiguration
# can ask a station for one configuration key by name: the
# GetConfiguration.req CALL carries the key SupportedFeatureProfiles
# (section 9.1.29) and nothing else (section 6.23). The station answers
# with that key and its value, and no unknown key.

Meta
    Name:        Configuration get one key accepted
    Id:          configuration_getkey_accepted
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

Scenario: CSMS retrieves SupportedFeatureProfiles; station responds with it
    Given the operator asks the CSMS to send GetConfiguration to station "CP01"
          with fields key=["SupportedFeatureProfiles"]
    When  the CSMS sends GetConfiguration with key "SupportedFeatureProfiles"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to GetConfiguration with key "SupportedFeatureProfiles" and value "Core"

Teardown
    Disconnect station "CP01"
