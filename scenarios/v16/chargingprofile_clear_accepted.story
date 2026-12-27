# Charging profiles set and cleared.
#
# The CSMS sets three charging profiles (OCPP 1.6 section 5.16), one for
# each purpose of section 3.13.1:
#
#   1. ChargePointMaxProfile on connector 0, for the whole station.
#   2. TxDefaultProfile on the connector, for new transactions.
#   3. TxProfile on the connector, for the running transaction.
#
# Then it clears them with ClearChargingProfile (section 5.5) in the three
# ways of section 6.13: by the id of a profile, by connector, purpose and
# stack level, and all that are left, with a request without fields.
#
# The prerequisite starts the transaction. Teardown ends it: a story never
# leaves a transaction open (transactionId 0 stands for the id that the CSMS
# assigned).

Meta
    Name:        Charging profiles set and cleared
    Id:          chargingprofile_clear_accepted
    Spec-Ref:    OCPP-J 1.6 -5.5 ClearChargingProfile, -5.16 SetChargingProfile, -6.13 ClearChargingProfile.req
    Tags:        ocpp1.6, smartcharging, transaction, csms-initiated, wire-only
    Stations:    1
    Timeout:     390s
    Parameters:  connectorId, valid_idTag, meterStart, meterStop
    Depends:
      - id:    transaction_pluginfirst_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS sets three profiles and clears them in three ways
    Given the operator asks the CSMS to send SetChargingProfile 1 with purpose "ChargePointMaxProfile"
          and stackLevel 0 and limit "6.0" for connector 0 to station "CP01" for 3600 seconds
    When  the CSMS sends SetChargingProfile with purpose "ChargePointMaxProfile" and stackLevel 0
          for connector 0 to station "CP01" within 30 seconds
    Then  the charging profile of station "CP01" has a chargingProfileId of its own
    And   the charging profile of station "CP01" has an absolute or relative schedule with limit "6.0"
    And   station "CP01" responds to SetChargingProfile with status "Accepted"

    Given the operator asks the CSMS to send SetChargingProfile 2 with purpose "TxDefaultProfile"
          and stackLevel 0 and limit "6.0" for connector {connectorId} to station "CP01" for 3600 seconds
    When  the CSMS sends SetChargingProfile with purpose "TxDefaultProfile" and stackLevel 0
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  the charging profile of station "CP01" has a chargingProfileId of its own
    And   the charging profile of station "CP01" has an absolute or relative schedule with limit "6.0"
    And   station "CP01" responds to SetChargingProfile with status "Accepted"

    Given the operator asks the CSMS to send SetChargingProfile 3 with purpose "TxProfile"
          and stackLevel 0 and limit "6.0" for connector {connectorId} to station "CP01" for 3600 seconds
    When  the CSMS sends SetChargingProfile with purpose "TxProfile" and stackLevel 0
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  the charging profile of station "CP01" has a chargingProfileId of its own
    And   the charging profile of station "CP01" has an absolute or relative schedule with limit "6.0"
    And   station "CP01" responds to SetChargingProfile with status "Accepted"

    Given the operator asks the CSMS to send ClearChargingProfile
          for the charging profile with purpose "ChargePointMaxProfile" to station "CP01"
    When  the CSMS sends ClearChargingProfile for the charging profile with purpose "ChargePointMaxProfile"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to ClearChargingProfile with status "Accepted"

    Given the operator asks the CSMS to send ClearChargingProfile to station "CP01"
          with fields connectorId={connectorId},chargingProfilePurpose="TxDefaultProfile",stackLevel=0
    When  the CSMS sends ClearChargingProfile with purpose "TxDefaultProfile" and stackLevel 0
          for connector {connectorId} to station "CP01" within 30 seconds
    Then  station "CP01" responds to ClearChargingProfile with status "Accepted"

    Given the operator asks the CSMS to send ClearChargingProfile to station "CP01"
    When  the CSMS sends ClearChargingProfile for all charging profiles
          to station "CP01" within 30 seconds
    Then  station "CP01" responds to ClearChargingProfile with status "Accepted"

    When  station "CP01" sends Heartbeat
    Then  the CSMS responds to the Heartbeat within 30 seconds

Teardown
    When  station "CP01" stops transaction 0 with meterStop {meterStop} and reason "Local"
    Then  the CSMS accepts StopTransaction within 30 seconds
    And   Disconnect station "CP01"
