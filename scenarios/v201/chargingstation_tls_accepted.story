# Charging station TLS connection accepted.
#
# With security profile 2 the CSMS identifies itself with a server
# certificate, and the station with its password inside the TLS
# connection. The certificate of the CSMS is valid for its host, and has a
# serial number and a key of a sufficient length (section 1.4.1). The CSMS
# supports the four required cipher suites and refuses TLS versions older
# than 1.2 (A00.FR.313 to A00.FR.318). The station then connects over TLS,
# boots and reports its connector.

Meta
    Name:        Charging station TLS connection accepted
    Id:          chargingstation_tls_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.4 TLS with Basic Authentication Profile, -A 1.4.1 Certificate Properties
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 2

Scenario: Station connects over TLS to a CSMS with a valid certificate
    Then  the CSMS presents a valid server certificate
    And   the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256"
    And   the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384"
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_128_GCM_SHA256"
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_256_GCM_SHA384"
    And   the CSMS refuses TLS versions older than 1.2

    When  station "CP01" connects to the CSMS with security profile 2
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
