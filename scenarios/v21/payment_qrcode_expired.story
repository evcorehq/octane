# Payment with a wrong password in the QR code.
#
# A driver scans a QR code that is not valid (use case C25). The one-time
# password in the code is wrong. The CSMS shows that the code is not valid,
# and does not start a transaction (C25.FR.08).

Meta
    Name:        Payment with a wrong password in the QR code
    Id:          payment_qrcode_expired
    Spec-Ref:    OCPP 2.1 Part 2 -C25 Ad hoc payment via a QR code
    Tags:        ocpp2.1, payment, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS refuses the QR code and starts no transaction
    When  a driver scans the QR code of station "CP01" with
          {"evseId": 1, "maxEnergy": 20000, "fault": "wrong-totp"}

    Then  the CSMS sends nothing to station "CP01" for 5 seconds [C25.FR.08]

Teardown
    Disconnect station "CP01"
