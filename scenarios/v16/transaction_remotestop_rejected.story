# Transaction remote stop rejected.
#
# A station answers RemoteStopTransaction with status "Rejected" when
# the transactionId is not that of an ongoing transaction (OCPP 1.6
# section 5.12). The story runs a transaction and asks the CSMS to stop
# another one. The station rejects, and its own transaction goes on: the
# CSMS still takes its MeterValues.
#
# Teardown stops the transaction, because a CSMS may refuse a new
# transaction for an idTag that is still in one (section 7.2,
# ConcurrentTx).

Meta
    Name:        Transaction remote stop rejected
    Id:          transaction_remotestop_rejected
    Spec-Ref:    OCPP-J 1.6 -5.12 RemoteStopTransaction, -4.7 MeterValues
    Tags:        ocpp1.6, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop, meterValue, unknown_transactionId
    Depends:
      - id:    transaction_pluginfirst_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS asks to stop a transaction the station does not have
    Given the operator asks the CSMS to send RemoteStopTransaction to station "CP01"
          with fields transactionId={unknown_transactionId}
    When  the CSMS sends RemoteStopTransaction with transactionId {unknown_transactionId}
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStopTransaction with status "Rejected"

    When  station "CP01" sends MeterValues for connector {connectorId} with sampled value "{meterValue}"
    Then  the CSMS acknowledges MeterValues within 30 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
