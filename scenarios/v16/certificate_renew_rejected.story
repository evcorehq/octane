# Renewal of the station certificate that the station rejects.
#
# A station checks the certificate that the CSMS sends. When it is not
# valid for the station, it rejects and discards the certificate, and
# reports the security event InvalidChargePointCertificate (OCPP 1.6
# Security Whitepaper, use case A02, requirement A02.FR.07). The sequence
# under test:
#
#   1. The CSMS sends ExtendedTriggerMessage for
#      SignChargePointCertificate, with no connectorId.
#   2. The station sends SignCertificate, and the CSMS accepts it.
#   3. The CSMS sends CertificateSigned, and the station rejects it.
#   4. The station sends SecurityEventNotification, and the CSMS
#      acknowledges it.

Meta
    Name:        Station certificate renewal rejected
    Id:          certificate_renew_rejected
    Spec-Ref:    OCPP 1.6 Security Whitepaper -3 A02 Update Charge Point Certificate, A02.FR.07
    Tags:        ocpp1.6, security, certificate, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 3

Scenario: Station rejects the new certificate and reports it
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
    Then  station "CP01" responds to CertificateSigned with status "Rejected"

    When  station "CP01" sends SecurityEventNotification with type "InvalidChargePointCertificate"
    Then  the CSMS acknowledges SecurityEventNotification within 30 seconds

Teardown
    Disconnect station "CP01"
