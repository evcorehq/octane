# Security profile upgrade of a station.
#
# The CSMS moves a station to a higher security profile with
# ChangeConfiguration for the key SecurityProfile (OCPP 1.6 Security
# Whitepaper, use case A05). Once the station has connected with the new
# profile, the CSMS must refuse a lower one (A05.FR.09). The sequence
# under test:
#
#   1. The station connects with security profile 1 and boots.
#   2. The CSMS sends SecurityProfile 2, and the station accepts it.
#   3. The CSMS resets the station, which connects with profile 2, boots
#      and reports connector 0 and its connector.
#   4. The station tries profile 1 again, and the CSMS refuses it.
#   5. The station connects with profile 2.

Meta
    Name:        Station security profile upgrade accepted
    Id:          station_securityprofile_upgrade_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -2.6 A05 Upgrade Charge Point Security Profile
    Tags:        ocpp1.6, security, station, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s
    Parameters:  connectorId

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 1

Scenario: CSMS moves the station from security profile 1 to 2
    When  station "CP01" connects to the CSMS with security profile 1
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    Given the operator asks the CSMS to send ChangeConfiguration to station "CP01"
          with fields key="SecurityProfile",value="2"
    When  the CSMS sends ChangeConfiguration with key "SecurityProfile"
          and value "2" to station "CP01" within 30 seconds
    Then  station "CP01" responds to ChangeConfiguration with status "Accepted"

    Given the operator asks the CSMS to send Reset to station "CP01"
          with fields type="Hard"
    When  the CSMS sends Reset with type "Hard" to station "CP01" within 30 seconds
    Then  station "CP01" responds to Reset with status "Accepted"

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS with security profile 2
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" tries to connect to the CSMS with security profile 1
    Then  the CSMS refuses the connection [A05.FR.09]

    When  station "CP01" connects to the CSMS with security profile 2
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

Teardown
    Disconnect station "CP01"
