# Charging station subprotocol negotiation OCPP 2.1.
#
# A station names the OCPP versions it can speak in the
# Sec-WebSocket-Protocol header of its opening handshake (Part 4 section
# 3.1.2). The CSMS names the one that it selects in its answer. When it
# supports none of them, it completes the handshake without that header
# and closes the connection at once.
#
#   1. The station offers only "ocpp0.1", a name no OCPP version uses. The
#      CSMS selects nothing.
#   2. The station offers "ocpp0.1" and "ocpp2.1". The CSMS selects
#      "ocpp2.1", and the station boots on that connection.

Meta
    Name:        Charging station subprotocol negotiation OCPP 2.1
    Id:          chargingstation_subprotocol_negotiated_ocpp21
    Spec-Ref:    OCPP 2.1 Part 4 -3.1.2 OCPP version, -3.2 Server response
    Tags:        ocpp2.1, connection, wire-only
    Stations:    1
    Timeout:     60s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: CSMS declines an unknown subprotocol and selects ocpp2.1
    When  station "CP01" offers subprotocols "ocpp0.1" to the CSMS
    Then  the CSMS accepts none of the offered subprotocols

    When  station "CP01" offers subprotocols "ocpp0.1,ocpp2.1" to the CSMS
    Then  the CSMS selects subprotocol "ocpp2.1"

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

Teardown
    Disconnect station "CP01"
