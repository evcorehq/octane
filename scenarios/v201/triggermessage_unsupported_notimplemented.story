# Trigger message unsupported not implemented.
#
# The CSMS triggers a message that the station does not support (F06.FR.08).
# The station answers NotImplemented, and sends nothing.

Meta
    Name:        Trigger message unsupported not implemented
    Id:          triggermessage_unsupported_notimplemented
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F06 Trigger Message
    Tags:        ocpp2.0.1, ocpp2.1, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station does not have the message that the CSMS asks for
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "SignChargingStationCertificate"} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "SignChargingStationCertificate", "evse":
          "<none>"} to station "CP01" within 30 seconds [F06.FR.01]

    When  station "CP01" answers TriggerMessage {"status": "NotImplemented"}

Teardown
    Disconnect station "CP01"
