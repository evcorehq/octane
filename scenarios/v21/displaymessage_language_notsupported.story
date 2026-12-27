# Display message in an unknown language.
#
# The CSMS sets a message in a language that the station does not support
# (use case O01, O01.FR.18). The station answers LanguageNotSupported.

Meta
    Name:        Display message in an unknown language
    Id:          displaymessage_language_notsupported
    Spec-Ref:    OCPP 2.1 Part 2 -O01 Set DisplayMessage
    Tags:        ocpp2.1, displaymessage, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   station "CP01" is ready to answer GetDisplayMessages {"status": "Unknown"}

Scenario: Station refuses a message in a language that it does not support
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 2104, "priority": "NormalCycle", "message": {"format": "UTF8", "language": "nl",
          "content": "Welkom"}}} to station "CP01"
    Then  the CSMS sends SetDisplayMessage {"message": {"id": "<message>", "priority": "NormalCycle",
          "message": {"format": "UTF8", "language": "nl", "content": "Welkom"}}} to station "CP01" within 30
          seconds [O01]

    When  station "CP01" answers SetDisplayMessage {"status": "LanguageNotSupported"}

Teardown
    Disconnect station "CP01"
