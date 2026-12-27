# Contract certificate install.
#
# An EV installs its contract certificate with ISO 15118-2 (use case M01).
# The station forwards the request of the EV, and the CSMS answers with the
# response for the EV. Both are messages in EXI, the binary form of ISO 15118.

Meta
    Name:        Contract certificate install
    Id:          evcertificate_install_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M01 Certificate installation EV
    Tags:        ocpp2.0.1, ocpp2.1, certificate, iso15118, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: EV installs its contract certificate
    When  station "CP01" sends Get15118EVCertificate
          {"iso15118SchemaVersion": "urn:iso:15118:2:2013:MsgDef", "action": "Install", "exiRequest":
          "<iso15118-2-installation-request>"}
    Then  the CSMS answers {"status": "Accepted", "exiResponse": "<exi-message>"} within 30 seconds [M01]

Teardown
    Disconnect station "CP01"
