# Contract certificates of an EV with three contracts.
#
# An EV installs its contract certificates with ISO 15118-20 (use case M01).
# It has three contracts. The CSMS gives one certificate in each response,
# and says how many remain (M01.FR.07).

Meta
    Name:        Contract certificates of an EV with three contracts
    Id:          evcertificate_install_multiple
    Spec-Ref:    OCPP 2.1 Part 2 -M01 Certificate installation EV
    Tags:        ocpp2.1, certificate, iso15118, wire-only
    Stations:    1
    Timeout:     210s
    Depends:
      - id:    chargingstation_boot_accepted_ocpp21
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: EV gets three contract certificates, one after the other
    When  station "CP01" sends Get15118EVCertificate
          {"iso15118SchemaVersion": "urn:iso:std:iso:15118:-20:CommonMessages", "action": "Install",
          "exiRequest": "<iso15118-20-installation-request>", "maximumContractCertificateChains": 10, "prioritizedEMAIDs":
          ["DEEVCC00000001C", "DEEVCC000000029", "DEEVCC00000003E"]}
    Then  the CSMS answers {"status": "Accepted", "exiResponse": "<exi-message>", "remainingContracts": 2}
          within 30 seconds [M01.FR.04]

    When  station "CP01" sends Get15118EVCertificate
          {"iso15118SchemaVersion": "urn:iso:std:iso:15118:-20:CommonMessages", "action": "Install",
          "exiRequest": "<iso15118-20-installation-request>", "maximumContractCertificateChains": 10, "prioritizedEMAIDs":
          ["DEEVCC00000001C", "DEEVCC000000029", "DEEVCC00000003E"]}
    Then  the CSMS answers {"status": "Accepted", "exiResponse": "<exi-message>", "remainingContracts": 1}
          within 30 seconds [M01.FR.07]

    When  station "CP01" sends Get15118EVCertificate
          {"iso15118SchemaVersion": "urn:iso:std:iso:15118:-20:CommonMessages", "action": "Install",
          "exiRequest": "<iso15118-20-installation-request>", "maximumContractCertificateChains": 10, "prioritizedEMAIDs":
          ["DEEVCC00000001C", "DEEVCC000000029", "DEEVCC00000003E"]}
    Then  the CSMS answers {"status": "Accepted", "exiResponse": "<exi-message>", "remainingContracts": 0}
          within 30 seconds [M01.FR.07]

Teardown
    Disconnect station "CP01"
