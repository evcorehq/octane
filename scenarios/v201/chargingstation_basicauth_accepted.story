# Charging station basic authentication accepted.
#
# With security profile 1 the station authenticates itself with HTTP basic
# authentication: the username is its identity, and the password is the
# value of the variable BasicAuthPassword (A00.FR.204 and A00.FR.205).
# The CSMS checks both before it accepts the connection (A00.FR.207). It
# refuses a station that sends another username, no password or a wrong
# password. The station then connects with its password, boots and
# reports its connector.

Meta
    Name:        Charging station basic authentication accepted
    Id:          chargingstation_basicauth_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -A 1.3.2 Unsecured Transport with Basic Authentication Profile
    Tags:        ocpp2.0.1, ocpp2.1, security, connection, wire-only
    Stations:    1
    Timeout:     90s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01" with security profile 1

Scenario: CSMS accepts the station only with its identity and password
    When  station "CP01" tries to connect to the CSMS with security profile 1 and a wrong username
    Then  the CSMS refuses the connection [A00.FR.207]

    When  station "CP01" tries to connect to the CSMS with security profile 1 and no password
    Then  the CSMS refuses the connection [A00.FR.207]

    When  station "CP01" tries to connect to the CSMS with security profile 1 and a wrong password
    Then  the CSMS refuses the connection [A00.FR.207]

    When  station "CP01" connects to the CSMS with security profile 1
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification
          {"reason": "PowerUp", "chargingStation": {"model": "OCTANE", "vendorName": "EVCore"}}
    Then  the CSMS answers {"status": "Accepted", "currentTime": "<any>", "interval": "<any>"} within 30 seconds
          [B01.FR.02]

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>",
          "trigger": "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification",
          "component": {"name": "Connector", "evse": {"id": 1, "connectorId": 1}},
          "variable": {"name": "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
