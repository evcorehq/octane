# Charging station client certificate accepted.
#
# With security profile 3 the station identifies itself with a client
# certificate. The CSMS supports the four required cipher suites and refuses
# TLS versions older than 1.2 (A00.FR.416 to A00.FR.421). It accepts the
# certificate, and the station boots and reports its connector.

Meta
    Name:        Charging station client certificate accepted
    Id:          chargingstation_clientcertificate_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.6 TLS with Client Side Certificates Profile
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: CSMS accepts the station with its certificate
    Then  the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256" with security profile 3
    And   the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384" with security profile 3
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_128_GCM_SHA256" with security profile 3
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_256_GCM_SHA384" with security profile 3
    And   the CSMS refuses TLS versions older than 1.2 with security profile 3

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
