# Helper story — station connection established.
#
# Establishes a WebSocket connection to the CSMS using the OCPP-J
# subprotocol declared by the connection profile. This helper is the
# foundation of the lifecycle prerequisite chain used by most
# conformance stories.
#
# The station is registered first, without a security profile. A CSMS may
# refuse a station that it does not know, and an earlier story may have
# left the station with a security profile.
#
# Helper stories carry no Spec-Ref because they do not assert
# conformance to a specification section in their own right; they
# bring the system to a known state so that downstream conformance
# tests can run from a defined starting point.

Meta
    Name:      Station connection established
    Id:        station_connection_established
    Tags:      ocpp1.6, helper, lifecycle, wire-only
    Stations:  1
    Timeout:   10s

Scenario: Station opens an OCPP-J WebSocket to the CSMS
    Given the operator has registered station "CP01"
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state
