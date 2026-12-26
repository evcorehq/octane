# Transaction status station empty.
#
# The CSMS asks whether any transaction message waits, without a
# transactionId (use case E14). The station answers without ongoingIndicator
# that its queue is empty (E14.FR.08).

Meta
    Name:        Transaction status station empty
    Id:          transactionstatus_station_empty
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -E14 Check transaction status
    Tags:        ocpp2.0.1, ocpp2.1, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station has no transaction message in its queue
    When  the operator asks the CSMS to send GetTransactionStatus to station "CP01"
    Then  the CSMS sends GetTransactionStatus {"transactionId": "<none>"} to station "CP01" within 30 seconds [E14]

    When  station "CP01" answers GetTransactionStatus {"messagesInQueue": false}

Teardown
    Disconnect station "CP01"
