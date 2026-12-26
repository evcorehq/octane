# Battery swap without enough batteries.
#
# The CSMS asks the station for a battery swap for a driver (use case S02).
# The station has not enough batteries, so it answers Rejected with the
# reason NoBatteryAvailable (S02.FR.04).

Meta
    Name:        Battery swap without enough batteries
    Id:          batteryswap_remote_rejected
    Spec-Ref:    OCPP 2.1 Part 2 -S02 Battery Swap Remote Start
    Tags:        ocpp2.1, batteryswap, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: Station refuses a battery swap
    When  the operator asks the CSMS to send RequestBatterySwap
          {"requestId": 4201, "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to station "CP01"
    Then  the CSMS sends RequestBatterySwap
          {"requestId": "<swap>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"}} to station "CP01"
          within 30 seconds [S02]

    When  station "CP01" answers RequestBatterySwap
          {"status": "Rejected", "statusInfo": {"reasonCode": "NoBatteryAvailable"}}

Teardown
    Disconnect station "CP01"
