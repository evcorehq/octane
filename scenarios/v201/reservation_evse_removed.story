# Reservation EVSE removed.
#
# The CSMS reserves an EVSE, and then its connector becomes Faulted. The
# station ends the reservation, and reports the status Removed.

Meta
    Name:        Reservation EVSE removed
    Id:          reservation_evse_removed
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -H01 Reservation
    Tags:        ocpp2.0.1, ocpp2.1, reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the operator has provisioned id token "04A1B2C3" of type "ISO14443" with status "Accepted"

Scenario: A reserved EVSE has a fault
    When  the operator asks the CSMS to send ReserveNow
          {"id": 801, "expiryDateTime": "<now+300s>", "idToken": {"idToken": "04A1B2C3", "type": "ISO14443"},
          "evseId": 1} to station "CP01"
    Then  the CSMS sends ReserveNow {"id": "<reservation>", "expiryDateTime": "<any>", "idToken":
          {"idToken": "04A1B2C3", "type": "ISO14443"}, "evseId": 1, "connectorType": "<none>"} to station "CP01"
          within 30 seconds [H01]

    When  station "CP01" answers ReserveNow {"status": "Accepted"}

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Reserved", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 1, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Reserved", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Faulted", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 2, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Faulted", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends ReservationStatusUpdate
          {"reservationId": "<reservation>", "reservationUpdateStatus": "Removed"}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends StatusNotification
          {"timestamp": "<now>", "connectorStatus": "Available", "evseId": 1, "connectorId": 1}
    Then  the CSMS answers within 10 seconds

    When  station "CP01" sends NotifyEvent
          {"generatedAt": "<now>", "seqNo": 0, "eventData": [{"eventId": 3, "timestamp": "<now>", "trigger":
          "Delta", "actualValue": "Available", "eventNotificationType": "HardWiredNotification", "component":
          {"name": "Connector", "evse": {"id": 1, "connectorId": 1}}, "variable": {"name":
          "AvailabilityState"}}]}
    Then  the CSMS answers within 10 seconds

Teardown
    Disconnect station "CP01"
