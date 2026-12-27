# Transaction remote stop accepted.
#
# Validates that a CSMS implementing OCPP-J 1.6 -5.12
# RemoteStopTransaction can stop a running transaction, and that it
# handles the station's stop that follows. The sequence under test:
#
#   1. The CSMS sends RemoteStopTransaction.req with the transactionId
#      it assigned, and the station accepts.
#   2. The station stops the transaction with reason "Remote" (sections
#      4.10 and 7.36) and the CSMS accepts the StopTransaction.req.
#   3. The station reports the connector as Finishing, then as Available
#      when the cable is unplugged (section 4.9).
#
# The scenario depends on transaction_pluginfirst_accepted, so a
# transaction runs before the remote stop. The operator step and the
# check of the CALL both use the transactionId the CSMS assigned, which
# OCTANE keeps from the StartTransaction response; the stop uses it too
# (transactionId 0 stands for it).

Meta
    Name:        Transaction remote stop accepted
    Id:          transaction_remotestop_accepted
    Spec-Ref:    OCPP-J 1.6 -5.12 RemoteStopTransaction, -4.10 StopTransaction, -4.9 StatusNotification
    Tags:        ocpp1.6, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     270s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop
    Depends:
      - id:    transaction_pluginfirst_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS remotely stops a running transaction; station stops it
    Given the operator asks the CSMS to send RemoteStopTransaction for the running transaction to station "CP01"
    When  the CSMS sends RemoteStopTransaction for the running transaction to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStopTransaction with status "Accepted"

    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Remote"
    Then  the CSMS accepts StopTransaction within 30 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Finishing"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds
    And   connector {connectorId} of station "CP01" is in state "Available"

Teardown
    Disconnect station "CP01"
