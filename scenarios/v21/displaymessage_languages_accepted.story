# Display message in two languages.
#
# The CSMS sets a message in one language, with the same text in a second
# language in messageExtra (use case O01). The station accepts.

Meta
    Name:        Display message in two languages
    Id:          displaymessage_languages_accepted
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

Scenario: Station accepts a message in two languages
    When  the operator asks the CSMS to send SetDisplayMessage
          {"message": {"id": 2105, "priority": "NormalCycle", "message": {"format": "UTF8", "language": "en",
          "content": "Welcome"}, "messageExtra": [{"format": "UTF8", "language": "nl", "content": "Welkom"}]}}
          to station "CP01"
    Then  the CSMS sends SetDisplayMessage
          {"message": {"id": 2105, "priority": "NormalCycle", "message": {"format": "UTF8", "language": "en",
          "content": "Welcome"}, "messageExtra": [{"format": "UTF8", "language": "nl", "content": "Welkom"}]}}
          to station "CP01" within 30 seconds [O01]

    When  station "CP01" answers SetDisplayMessage {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
