# Charging profile for a running transaction accepted.
#
# With a TxProfile the CSMS limits the transaction that runs on a connector
# (OCPP 1.6 sections 3.13.1 and 5.16). The profile carries the transactionId
# that the CSMS gave in StartTransaction.conf, so it never limits another
# transaction. Its schedule is absolute, or relative to the start of the
# transaction (section 7.9).
#
# The prerequisite starts the transaction. Teardown ends it: a story never
# leaves a transaction open (transactionId 0 stands for the id that the CSMS
# assigned).

Meta
    Name:        Charging profile for a running transaction accepted
    Id:          chargingprofile_tx_accepted
    Spec-Ref:    OCPP-J 1.6 -5.16 SetChargingProfile, -7.8 ChargingProfile, -3.13.1 Charging profile purposes
    Tags:        ocpp1.6, smartcharging, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     240s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop
    Depends:
      - id:    transaction_pluginfirst_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets a profile for the running transaction; the station accepts it
    Given the operator asks the CSMS to send SetChargingProfile 1 with purpose "TxProfile"
          and stackLevel 0 and limit "6.0" for connector {connectorId} to station "CP01" for 3600 seconds
    When  the CSMS sends SetChargingProfile with purpose "TxProfile" and stackLevel 0
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  the charging profile of station "CP01" has an absolute or relative schedule with limit "6.0"
    And   station "CP01" responds to SetChargingProfile with status "Accepted"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
