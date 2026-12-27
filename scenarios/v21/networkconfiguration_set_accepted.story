# Network configuration set accepted.
#
# The CSMS sets the network configuration of a slot that the station does
# not use now, with the variables of the component NetworkConfiguration (use
# case B09, B09.FR.29 and B09.FR.30). The station has an APN and no VPN. It
# accepts each variable.

Meta
    Name:        Network configuration set accepted
    Id:          networkconfiguration_set_accepted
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

Scenario: CSMS sets the variables of a network configuration
    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable":
          {"name": "OcppCsmsUrl"}, "attributeValue": "wss://csms.example.com/ocpp"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "OcppInterface"}, "attributeValue":
          "Wireless0"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "OcppTransport"}, "attributeValue": "JSON"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "OcppVersion"}, "attributeValue": "OCPP21"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "MessageTimeout"},
          "attributeValue": "30"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable":
          {"name": "SecurityProfile"}, "attributeValue": "2"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "Identity"}, "attributeValue": "CP01"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "BasicAuthPassword"}, "attributeValue":
          "<new-password>"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable":
          {"name": "VpnEnabled"}, "attributeValue": "false"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "ApnEnabled"}, "attributeValue": "true"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "Apn"}, "attributeValue":
          "internet.example.com"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable":
          {"name": "ApnUserName"}, "attributeValue": "octane"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "ApnPassword"}, "attributeValue": "octane"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "ApnAuthentication"},
          "attributeValue": "AUTO"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "OcppCsmsUrl"}, "attributeType": "<none|Actual>",
          "attributeValue": "wss://csms.example.com/ocpp"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "OcppInterface"}, "attributeType": "<none|Actual>",
          "attributeValue": "Wireless0"}, {"component": {"name": "NetworkConfiguration", "instance": "2"},
          "variable": {"name": "OcppTransport"}, "attributeType": "<none|Actual>", "attributeValue": "JSON"},
          {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "OcppVersion"}, "attributeType": "<none|Actual>", "attributeValue": "OCPP21"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "MessageTimeout"},
          "attributeType": "<none|Actual>", "attributeValue": "30"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "SecurityProfile"}, "attributeType":
          "<none|Actual>", "attributeValue": "2"}, {"component": {"name": "NetworkConfiguration", "instance":
          "2"}, "variable": {"name": "Identity"}, "attributeType": "<none|Actual>", "attributeValue": "CP01"},
          {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "BasicAuthPassword"}, "attributeType": "<none|Actual>", "attributeValue": "<new-password>"},
          {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "VpnEnabled"},
          "attributeType": "<none|Actual>", "attributeValue": "false"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "ApnEnabled"}, "attributeType":
          "<none|Actual>", "attributeValue": "true"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "Apn"}, "attributeType": "<none|Actual>", "attributeValue":
          "internet.example.com"}, {"component": {"name": "NetworkConfiguration", "instance": "2"},
          "variable": {"name": "ApnUserName"}, "attributeType": "<none|Actual>", "attributeValue": "octane"},
          {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "ApnPassword"}, "attributeType": "<none|Actual>", "attributeValue": "octane"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "ApnAuthentication"},
          "attributeType": "<none|Actual>", "attributeValue": "AUTO"}]} to station "CP01" within 30 seconds
          [A01.FR.02]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable":
          {"name": "OcppCsmsUrl"}, "attributeStatus": "Accepted"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "OcppInterface"}, "attributeStatus":
          "Accepted"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "OcppTransport"}, "attributeStatus": "Accepted"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "OcppVersion"}, "attributeStatus": "Accepted"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "MessageTimeout"},
          "attributeStatus": "Accepted"}, {"component": {"name": "NetworkConfiguration", "instance": "2"},
          "variable": {"name": "SecurityProfile"}, "attributeStatus": "Accepted"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "Identity"}, "attributeStatus":
          "Accepted"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "BasicAuthPassword"}, "attributeStatus": "Accepted"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "VpnEnabled"}, "attributeStatus": "Accepted"}, {"component":
          {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name": "ApnEnabled"},
          "attributeStatus": "Accepted"}, {"component": {"name": "NetworkConfiguration", "instance": "2"},
          "variable": {"name": "Apn"}, "attributeStatus": "Accepted"}, {"component": {"name":
          "NetworkConfiguration", "instance": "2"}, "variable": {"name": "ApnUserName"}, "attributeStatus":
          "Accepted"}, {"component": {"name": "NetworkConfiguration", "instance": "2"}, "variable": {"name":
          "ApnPassword"}, "attributeStatus": "Accepted"}, {"component": {"name": "NetworkConfiguration",
          "instance": "2"}, "variable": {"name": "ApnAuthentication"}, "attributeStatus": "Accepted"}]}

Teardown
    Disconnect station "CP01"
