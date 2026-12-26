# Trigger message custom trigger accepted.
#
# The CSMS asks for a message that OCPP does not define, with
# requestedMessage CustomTrigger and the name in customTrigger (use case
# F06). The station knows the name and accepts.

Meta
    Name:        Trigger message custom trigger accepted
    Id:          triggermessage_customtrigger_accepted
    Spec-Ref:    OCPP 2.1 Part 2 -F06 Trigger Message
    Tags:        ocpp2.1, triggermessage, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station accepts a custom trigger
    When  the operator asks the CSMS to send TriggerMessage
          {"requestedMessage": "CustomTrigger", "customTrigger": "Custom2", "evse": {"id": 1}} to station "CP01"
    Then  the CSMS sends TriggerMessage {"requestedMessage": "CustomTrigger", "customTrigger":
          "Custom2", "evse": {"id": 1}} to station "CP01" within 30 seconds [F06.FR.20]

    When  station "CP01" answers TriggerMessage {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
