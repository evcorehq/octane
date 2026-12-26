# DER alarm.
#
# The voltage of the grid is too low, and the station trips (use case R05).
# It reports the start of the alarm to the CSMS, and five seconds later its
# end.

Meta
    Name:        DER alarm
    Id:          deralarm_undervoltage_reported
    Spec-Ref:    OCPP 2.1 Part 2 -R05 Charging station reporting a DER event
    Tags:        ocpp2.1, der, alarm, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station reports a grid fault and its end
    When  station "CP01" sends NotifyDERAlarm
          {"controlType": "LVMustTrip", "gridEventFault": "UnderVoltage", "alarmEnded": false, "timestamp":
          "<now>"}
    Then  the CSMS answers within 10 seconds

    When  wait 5 seconds

    When  station "CP01" sends NotifyDERAlarm
          {"controlType": "LVMustTrip", "gridEventFault": "UnderVoltage", "alarmEnded": true, "timestamp":
          "<now>"}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
