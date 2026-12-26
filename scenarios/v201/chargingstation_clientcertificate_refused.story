# Charging station client certificate refused.
#
# With security profile 3 the CSMS checks the certificate of the station,
# and ends the connection when there is no valid one (A00.FR.407). First the
# station has no certificate, and then one that no trusted CA signed. At
# last it connects with its own certificate, boots and reports its
# connector.

Meta
    Name:        Charging station client certificate refused
    Id:          chargingstation_clientcertificate_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.6 TLS with Client Side Certificates Profile
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: CSMS refuses the station without a valid certificate
    When  station "CP01" tries to connect to the CSMS with security profile 3 and no certificate
    Then  the CSMS refuses the connection [A00.FR.407]

    When  station "CP01" tries to connect to the CSMS with security profile 3 and an unknown certificate
    Then  the CSMS refuses the connection [A00.FR.407]

    When  station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
