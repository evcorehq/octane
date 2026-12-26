# Composite schedule of the station.
#
# The CSMS asks for the composite schedule of the whole station, with evseId
# 0: the limits that follow from all charging profiles for the next 300
# seconds (use case K08). The station answers with it.

Meta
    Name:        Composite schedule of the station
    Id:          compositeschedule_station_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K08 Get Composite Schedule
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station calculates its composite schedule
    When  the operator asks the CSMS to send GetCompositeSchedule
          {"evseId": 0, "duration": 300, "chargingRateUnit": "A"} to station "CP01"
    Then  the CSMS sends GetCompositeSchedule
          {"evseId": 0, "duration": 300, "chargingRateUnit": "A"} to station "CP01" within 30 seconds [K08]

    When  station "CP01" answers GetCompositeSchedule
          {"status": "Accepted", "schedule": {"evseId": 0, "duration": 300, "scheduleStart": "<now>",
          "chargingRateUnit": "A", "chargingSchedulePeriod": [{"startPeriod": 0, "limit": 10.0}]}}

Teardown
    Disconnect station "CP01"
