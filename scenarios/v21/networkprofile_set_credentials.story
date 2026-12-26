# Network profile set with credentials.
#
# The CSMS gives the station a network profile with the identity and the
# password that the station has to use with it (use case B09, B09.FR.14).
# The station stores it in the slot and accepts.

Meta
    Name:        Network profile set with credentials
    Id:          networkprofile_set_credentials
    Spec-Ref:    OCPP 2.1 Part 2 -B09 Setting a new NetworkConnectionProfile
    Tags:        ocpp2.1, devicemodel, security, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station answers Accepted to a network profile with credentials
    When  the operator asks the CSMS to send SetNetworkProfile
          {"configurationSlot": 1, "connectionData": {"ocppVersion": "OCPP21", "ocppTransport": "JSON",
          "ocppCsmsUrl": "ws://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 1,
          "ocppInterface": "Wired0", "identity": "CP01", "basicAuthPassword": "<new-password>"}} to station
          "CP01"
    Then  the CSMS sends SetNetworkProfile
          {"configurationSlot": 1, "connectionData": {"ocppVersion": "OCPP21", "ocppTransport": "JSON",
          "ocppCsmsUrl": "ws://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 1,
          "ocppInterface": "Wired0", "identity": "CP01", "basicAuthPassword": "<new-password>"}} to station
          "CP01" within 30 seconds [B09.FR.14]

    When  station "CP01" answers SetNetworkProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
