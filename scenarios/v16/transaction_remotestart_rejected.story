# Transaction remote start rejected.
#
# A station may refuse a RemoteStartTransaction request, for example
# when the connector is not free or the station cannot start a
# transaction now. It then answers with status Rejected (OCPP 1.6
# sections 5.11 and 7.39, RemoteStartStopStatus), and no transaction
# starts.
#
# The story checks that the CSMS sends a well-formed
# RemoteStartTransaction request and takes the Rejected answer without
# a protocol error. The station sends no StartTransaction afterwards.

Meta
    Name:        Transaction remote start rejected
    Id:          transaction_remotestart_rejected
    Spec-Ref:    OCPP-J 1.6 -5.11 RemoteStartTransaction
    Tags:        ocpp1.6, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId, valid_idTag

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{valid_idTag}" with status "Accepted"

Scenario: CSMS asks for a remote start; station rejects it
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds
    And   station "CP01" is in the connected state

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds
    And   station "CP01" is in the registered state

    When  station "CP01" sends StatusNotification for connector 0 with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    When  station "CP01" sends StatusNotification for connector {connectorId} with status "Available"
    Then  the CSMS acknowledges the status within 10 seconds

    Given the operator asks the CSMS to send RemoteStartTransaction to station "CP01"
          with fields connectorId={connectorId},idTag="{valid_idTag}"
    When  the CSMS sends RemoteStartTransaction with connectorId {connectorId}
          and idTag "{valid_idTag}" to station "CP01" within 30 seconds
    Then  station "CP01" responds to RemoteStartTransaction with status "Rejected"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
