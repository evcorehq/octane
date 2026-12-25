# Password update of a station.
#
# The CSMS gives a station a new password with ChangeConfiguration for
# the key AuthorizationKey (OCPP 1.6 Security Whitepaper, use case A01).
# When the station accepts it, the CSMS must stop accepting the old
# password (A01.FR.03). The sequence under test:
#
#   1. The station connects with its password and boots.
#   2. The CSMS sends a new password of 16 to 20 bytes in hexadecimal
#      form (A00.FR.205), and the station accepts it.
#   3. The station disconnects. The CSMS refuses the old password and
#      accepts the new one.
#
# The parameter security_profile is 1, or 2 for a CSMS that serves TLS only.
# The short wait gives the CSMS time to store the new password.

Meta
    Name:        Station password update accepted
    Id:          station_password_update_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -2.6 A01 Update Charge Point Password for HTTP Basic Authentication
    Tags:        security, station, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  security_profile

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile {security_profile}

Scenario: CSMS gives the station a new password
    When  station "CP01" connects to the CSMS with security profile {security_profile}
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    Given the operator asks the CSMS to give station "CP01" a new password
    When  the CSMS sends ChangeConfiguration with a new password to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeConfiguration with status "Accepted"

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" tries to connect to the CSMS with security profile {security_profile}
    Then  the CSMS refuses the connection

    When  station "CP01" stores the new password
    And   station "CP01" connects to the CSMS with security profile {security_profile}
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

Teardown
    Disconnect station "CP01"
