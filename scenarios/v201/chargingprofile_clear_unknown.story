# Charging profile to clear is unknown.
#
# The CSMS clears a charging profile by its purpose, stack level and EVSE
# (use case K10). The station has none, and answers Unknown.

Meta
    Name:        Charging profile to clear is unknown
    Id:          chargingprofile_clear_unknown
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -K10 Clear Charging Profile
    Tags:        ocpp2.0.1, ocpp2.1, smartcharging, csms-initiated, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: Station has no profile that fits the criteria
    When  the operator asks the CSMS to send ClearChargingProfile
          {"chargingProfileCriteria": {"evseId": 1, "chargingProfilePurpose": "TxDefaultProfile", "stackLevel":
          0}} to station "CP01"
    Then  the CSMS sends ClearChargingProfile
          {"chargingProfileId": "<none>", "chargingProfileCriteria": {"evseId": 1, "chargingProfilePurpose":
          "TxDefaultProfile", "stackLevel": 0}} to station "CP01" within 30 seconds [K10.FR.02]

    When  station "CP01" answers ClearChargingProfile {"status": "Unknown"}

Teardown
    Disconnect station "CP01"
