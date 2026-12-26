# Connector unlock unlocked.
#
# The CSMS asks the station to unlock a connector, for example for a driver
# who cannot take the cable out (use case F05). The station unlocks it.

Meta
    Name:        Connector unlock unlocked
    Id:          connector_unlock_unlocked
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -F05 Remotely Unlock Connector
    Tags:        ocpp2.0.1, ocpp2.1, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS unlocks a connector
    When  the operator asks the CSMS to send UnlockConnector {"evseId": 1, "connectorId": 1} to station "CP01"
    Then  the CSMS sends UnlockConnector {"evseId": 1, "connectorId": 1} to station "CP01" within 30 seconds [F05]

    When  station "CP01" answers UnlockConnector {"status": "Unlocked"}

Teardown
    Disconnect station "CP01"
