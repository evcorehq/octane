# Certificate status of a sub CA.
#
# The station asks for the status of a sub CA of its V2G certificate (use
# case M06). The CSMS asks the OCSP responder, and gives its response to the
# station (M06.FR.03): an OCSPResponse about this sub CA (M06.FR.08 and
# M06.FR.09).

Meta
    Name:        Certificate status of a sub CA
    Id:          certificatestatus_subca_accepted
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -M06 Get V2G Charging Station Certificate status
    Tags:        ocpp2.0.1, ocpp2.1, certificate, iso15118, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS
    And   the run has the value "sub-ca-hash-data"

Scenario: CSMS gives the OCSP response for a sub CA
    When  station "CP01" sends GetCertificateStatus {"ocspRequestData": "<sub-ca-hash-data>"}
    Then  the CSMS answers {"status": "Accepted", "ocspResult": "<ocsp-response:sub-ca-hash-data>"} within 30 seconds
          [M06.FR.02, M06.FR.03, M06.FR.08, M06.FR.09]

Teardown
    Disconnect station "CP01"
