# TLS connection of a station with a client certificate.
#
# With security profile 3 both sides identify themselves with a
# certificate: the CSMS with its server certificate, and the station with
# its client certificate (OCPP 1.6 Security Whitepaper section 2.5). The
# commonName of the client certificate is the serial number of the
# station, and its organizationName is the owner of the station. The
# sequence under test:
#
#   1. The CSMS supports the four required cipher suites, and refuses TLS
#      versions older than 1.2 (section 2.5.1).
#   2. The station asks for a connection without a certificate. The CSMS
#      refuses it.
#   3. The station uses its certificate, boots and reports connector 0
#      and its connector.

Meta
    Name:        Station client certificate accepted
    Id:          station_clientcertificate_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -2.5 TLS with Client Side Certificates Profile
    Tags:        ocpp1.6, security, station, connection, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  connectorId

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: CSMS accepts the station only with its client certificate
    Then  the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256" with security profile 3
    And   the CSMS supports cipher suite "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384" with security profile 3
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_128_GCM_SHA256" with security profile 3
    And   the CSMS supports cipher suite "TLS_RSA_WITH_AES_256_GCM_SHA384" with security profile 3
    And   the CSMS refuses TLS versions older than 1.2 with security profile 3

    When  station "CP01" tries to connect to the CSMS with security profile 3 and no certificate
    Then  the CSMS refuses the connection [A00.FR.407]

    When  station "CP01" connects to the CSMS with security profile 3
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
