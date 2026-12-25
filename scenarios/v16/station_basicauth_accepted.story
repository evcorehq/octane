# Basic authentication of a station.
#
# With security profile 1 the station authenticates itself with HTTP
# basic authentication: the username is its identity, and the password
# is the value of AuthorizationKey (OCPP 1.6 Security Whitepaper section
# 2.3). Profile 2 does the same over TLS (section 2.4), so a CSMS that
# serves TLS only runs this story with security_profile 2. The CSMS must
# check both before it accepts the connection. The sequence under test:
#
#   1. The station asks for a connection without a password, and with a
#      wrong password. The CSMS refuses both.
#   2. The station uses its password. The CSMS accepts the connection.
#   3. The station boots and reports connector 0 and its connector.

Meta
    Name:        Station basic authentication accepted
    Id:          station_basicauth_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -2.3 Unsecured Transport with Basic Authentication Profile
    Tags:        security, station, connection, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId, security_profile

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile {security_profile}

Scenario: CSMS accepts the station only with its password
    When  station "CP01" tries to connect to the CSMS with security profile {security_profile} and no password
    Then  the CSMS refuses the connection

    When  station "CP01" tries to connect to the CSMS with security profile {security_profile} and a wrong password
    Then  the CSMS refuses the connection

    When  station "CP01" connects to the CSMS with security profile {security_profile}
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
