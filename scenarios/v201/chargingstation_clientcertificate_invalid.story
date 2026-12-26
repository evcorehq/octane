# Charging station with an invalid client certificate.
#
# With security profile 3 the CSMS checks that the certificate of the
# station is valid and belongs to the station, and ends the connection when
# it is not (A00.FR.405 and A00.FR.407). The CA of the CSMS signed both
# certificates of this story. The first one has expired. The second one is
# valid, but its commonName is the serial number of another station. At last
# the station connects with its own certificate and boots.

Meta
    Name:        Charging station with an invalid client certificate
    Id:          chargingstation_clientcertificate_invalid
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.6 TLS with Client Side Certificates Profile
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: CSMS refuses an expired certificate and the one of another station
    When  station "CP01" tries to connect to the CSMS with security profile 3 and an expired certificate
    Then  the CSMS refuses the connection [A00.FR.407]

    When  station "CP01" tries to connect to the CSMS with security profile 3 and the certificate of another station
    Then  the CSMS refuses the connection [A00.FR.405]

    When  station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

Teardown
    Disconnect station "CP01"
