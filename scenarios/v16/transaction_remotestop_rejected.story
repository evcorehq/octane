# Transaction remote stop rejected.
#
# The CSMS asks the station to stop the running transaction, and the
# station answers with status "Rejected": the command will not be executed
# (OCPP 1.6 sections 5.12 and 7.39). The transaction goes on, so the CSMS
# still takes its MeterValues and, at the end, its StopTransaction.
#
# The CSMS sends the transactionId that it assigned. Section 5.12 does not
# ask a CSMS to send the command for a transaction that it does not know,
# so the story does not ask for that.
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
    Parameters:  connectorId, valid_idTag, meterStart, meterStop, meterValue
    Depends:
      - id:    transaction_pluginfirst_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station rejects the remote stop; its transaction goes on
    Given the operator asks the CSMS to send RemoteStopTransaction for the running transaction to station "CP01"
    When  the CSMS sends RemoteStopTransaction for the running transaction to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStopTransaction with status "Rejected"

    When  station "CP01" sends MeterValues for connector {connectorId} with sampled value "{meterValue}"
    Then  the CSMS acknowledges MeterValues within 30 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
