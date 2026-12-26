# Network profile set accepted.
#
# The CSMS gives the station a network profile: how to connect to a CSMS
# (use case B09). The station stores it in the slot and accepts.

Meta
    Name:        Network profile set accepted
    Id:          networkprofile_set_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -B09 Setting a new NetworkConnectionProfile
    Tags:        ocpp2.0.1, ocpp2.1, devicemodel, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station answers Accepted to a new network profile
    When  the operator asks the CSMS to send SetNetworkProfile
          {"configurationSlot": 1, "connectionData": {"ocppVersion": "OCPP20", "ocppTransport": "JSON",
          "ocppCsmsUrl": "wss://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 1,
          "ocppInterface": "Wired0"}} to station "CP01"
    Then  the CSMS sends SetNetworkProfile
          {"configurationSlot": 1, "connectionData": {"ocppVersion": "OCPP20", "ocppTransport": "JSON",
          "ocppCsmsUrl": "wss://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 1,
          "ocppInterface": "Wired0"}} to station "CP01" within 30 seconds [B09]

    When  station "CP01" answers SetNetworkProfile {"status": "Accepted"}

Teardown
    Disconnect station "CP01"
