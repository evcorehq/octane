# Security profile upgrade accepted.
#
# The CSMS gives the station a network profile with a higher security
# profile, and puts its slot first in NetworkConfigurationPriority (use case
# A05). The station restarts and connects with the new profile. After that
# the CSMS accepts no connection with the lower one (A05.FR.07).

Meta
    Name:        Security profile upgrade accepted
    Id:          securityprofile_upgrade_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A05 Upgrade Charging Station Security Profile, -B09 Setting a new NetworkConnectionProfile, -B10 Migrate to new ConnectionProfile
    Tags:        ocpp2.0.1, ocpp2.1, security, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 1

Scenario: CSMS moves the station from security profile 1 to 2
    When  station "CP01" connects to the CSMS with security profile 1
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<now>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  the operator asks the CSMS to send SetNetworkProfile
          {"configurationSlot": 2, "connectionData": {"ocppVersion": "OCPP20", "ocppTransport": "JSON",
          "ocppCsmsUrl": "wss://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 2,
          "ocppInterface": "Wired0"}} to station "CP01"
    Then  the CSMS sends SetNetworkProfile
          {"configurationSlot": 2, "connectionData": {"ocppVersion": "OCPP20", "ocppTransport": "JSON",
          "ocppCsmsUrl": "wss://csms.example.com/ocpp", "messageTimeout": 30, "securityProfile": 2,
          "ocppInterface": "Wired0"}} to station "CP01" within 30 seconds [B09]

    When  station "CP01" answers SetNetworkProfile {"status": "Accepted"}

    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "NetworkConfigurationPriority"}, "attributeValue": "2,1"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "OCPPCommCtrlr"},
          "variable": {"name": "NetworkConfigurationPriority"}, "attributeType": "<none|Actual>",
          "attributeValue": "2,1"}]} to station "CP01" within 30 seconds [B10]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "OCPPCommCtrlr"}, "variable": {"name":
          "NetworkConfigurationPriority"}, "attributeStatus": "Accepted"}]}

    When  the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"
    Then  the CSMS sends Reset {"type": "<OnIdle|Immediate>", "evseId": "<none>"} to station "CP01" within 30
          seconds [B11]

    When  station "CP01" answers Reset {"status": "Accepted"}

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" connects to the CSMS with security profile 2
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "RemoteReset", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<now>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" tries to connect to the CSMS with security profile 1
    Then  the CSMS refuses the connection [A05.FR.07]

    When  station "CP01" connects to the CSMS with security profile 2
    Then  the OCPP-J handshake completes within 5 seconds

Teardown
    Disconnect station "CP01"
