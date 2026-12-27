# TLS connection of a station.
#
# With security profile 2 the CSMS identifies itself with a server
# certificate, and the station with its password inside the TLS
# connection (OCPP 1.6 Security Whitepaper section 2.4). The sequence
# under test:
#
#   1. The certificate of the CSMS is valid for its host, has a serial
#      number and has a key of a sufficient length (section 2.6.1).
#   2. The CSMS supports the four required cipher suites, and refuses TLS
#      versions older than 1.2 (section 2.4.1).
#   3. The station connects over TLS, boots and reports connector 0 and
#      its connector.

Meta
    Name:        Station TLS connection accepted
    Id:          station_tls_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -2.4 TLS with Basic Authentication Profile, -2.6.1 Certificate Properties
    Tags:        ocpp1.6, security, station, connection, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId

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

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

Teardown
    Disconnect station "CP01"
