# Station subprotocol negotiation.
#
# A station names the OCPP versions it can speak in the
# Sec-WebSocket-Protocol header of its opening handshake, in order of
# preference (OCPP-J 1.6 section 3.1.2). The CSMS picks one it supports
# and names it in its answer. When it supports none of them, it
# completes the handshake without that header and closes the
# connection at once (section 3.2).
#
# The story makes two opening handshakes for the same station:
#
#   1. It offers only "ocpp0.1", a name no OCPP version uses. The CSMS
#      must complete the handshake without the header, as section 3.2
#      prescribes. A refused upgrade fails the story.
#   2. It offers "ocpp0.1" and "ocpp1.6". The CSMS must select
#      "ocpp1.6". The station then boots on that connection, to show the
#      session works.

Meta
    Name:        Station subprotocol negotiation
    Id:          station_subprotocol_negotiated
    Spec-Ref:    OCPP-J 1.6 -3.1.2 OCPP version, -3.2 Server response
    Tags:        ocpp1.6, station, connection, wire-only
    Stations:    1
    Timeout:     60s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: CSMS declines an unknown subprotocol and selects ocpp1.6
    When  station "CP01" offers subprotocols "ocpp0.1" to the CSMS
    Then  the CSMS accepts none of the offered subprotocols

    When  station "CP01" offers subprotocols "ocpp0.1,ocpp1.6" to the CSMS
    Then  the CSMS selects subprotocol "ocpp1.6"

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

Teardown
    Disconnect station "CP01"
