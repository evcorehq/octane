# Charging station connection established.
#
# The station opens an OCPP-J WebSocket to the CSMS with the subprotocol
# ocpp2.0.1. The operator registers the station first, without a security
# profile, because a CSMS may refuse a station that it does not know, and
# an earlier story may have left another profile.
#
# Most stories need this step. It asserts nothing about the specification
# in its own right.

Meta
    Name:        Charging station connection established
    Id:          chargingstation_connection_established
    Tags:        ocpp2.0.1, ocpp2.1, helper, lifecycle, wire-only
    Stations:    1
    Timeout:     10s

Scenario: Station opens an OCPP-J WebSocket to the CSMS
    Given the operator has registered station "CP01"
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state
