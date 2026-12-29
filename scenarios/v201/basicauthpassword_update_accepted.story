# Basic authentication password update accepted.
#
# The CSMS sets a new BasicAuthPassword (use case A01). The station accepts,
# disconnects, and connects with the new password. From then on the CSMS
# refuses the old one (A01.FR.03).

Meta
    Name:        Basic authentication password update accepted
    Id:          basicauthpassword_update_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A01 Update Charging Station Password for HTTP Basic Authentication
    Tags:        ocpp2.0.1, ocpp2.1, security, csms-initiated, wire-only
    Stations:    1
    Timeout:     180s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 1

Scenario: CSMS gives the station a new password
    When  station "CP01" connects to the CSMS with security profile 1
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<now>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  the operator asks the CSMS to send SetVariables
          {"setVariableData": [{"component": {"name": "SecurityCtrlr"}, "variable": {"name":
          "BasicAuthPassword"}, "attributeValue": "<new-password>"}]} to station "CP01"
    Then  the CSMS sends SetVariables {"setVariableData": [{"component": {"name": "SecurityCtrlr"},
          "variable": {"name": "BasicAuthPassword"}, "attributeType": "<none|Actual>", "attributeValue":
          "<new-password>"}]} to station "CP01" within 30 seconds [A01.FR.02]

    When  station "CP01" answers SetVariables
          {"setVariableResult": [{"component": {"name": "SecurityCtrlr"}, "variable": {"name":
          "BasicAuthPassword"}, "attributeStatus": "Accepted"}]}

    When  wait 1 second
    And   Disconnect station "CP01"
    And   wait 3 seconds
    And   station "CP01" tries to connect to the CSMS with security profile 1
    Then  the CSMS refuses the connection [A01.FR.03]

    When  station "CP01" stores the new password
    And   station "CP01" connects to the CSMS with security profile 1
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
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

Teardown
    Disconnect station "CP01"
