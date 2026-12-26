# Old TLS version refused.
#
# With security profile 2 the station and the CSMS only use TLS 1.2 or
# later, and both check the version (A00.FR.313, A00.FR.314). The CSMS ends a
# connection attempt with an older version (A00.FR.315).

Meta
    Name:        Old TLS version refused
    Id:          chargingstation_tls_version_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.4 TLS with Basic Authentication Profile
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     60s

Background
    Given the CSMS is reachable

Scenario: CSMS refuses a connection with an old TLS version
    Then  the CSMS refuses TLS versions older than 1.2
