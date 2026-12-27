# Renewal of the station certificate by request of the CSMS.
#
# The CSMS asks a station for a new client certificate (OCPP 1.6 Security
# Whitepaper, use case A02). The sequence under test:
#
#   1. The CSMS sends ExtendedTriggerMessage for
#      SignChargePointCertificate, with no connectorId.
#   2. The station generates a key pair and sends SignCertificate with a
#      Certificate Signing Request. The CSMS accepts it (A02.FR.11).
#   3. The CSMS sends CertificateSigned with a certificate for the new
#      key and for this station, and the station accepts it.
#   4. The station reconnects with the new certificate (A02.FR.08).

Meta
    Name:        Station certificate renewal accepted
    Id:          certificate_renew_accepted
    Spec-Ref:    OCPP 1.6 Security Whitepaper -3 A02 Update Charge Point Certificate by request of Central System
    Tags:        ocpp1.6, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: Station gets a new certificate and connects with it
    When  station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    Given the operator asks the CSMS to send ExtendedTriggerMessage to station "CP01"
          with fields requestedMessage="SignChargePointCertificate"
    When  the CSMS sends ExtendedTriggerMessage with requestedMessage "SignChargePointCertificate"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to ExtendedTriggerMessage with status "Accepted"

    When  station "CP01" sends SignCertificate for a new key pair
    Then  the CSMS responds to SignCertificate with status "Accepted" within 30 seconds

    When  the CSMS sends CertificateSigned with the signed certificate
          to station "CP01" within 60 seconds
    Then  station "CP01" responds to CertificateSigned with status "Accepted"

    When  station "CP01" switches to the signed certificate
    And   Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS with security profile 3
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

Teardown
    Disconnect station "CP01"
