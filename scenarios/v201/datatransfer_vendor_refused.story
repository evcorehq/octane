# Data transfer vendor refused.
#
# The station sends a DataTransferRequest with a vendorId that the CSMS does
# not know (use case P02). The CSMS answers UnknownVendorId,
# UnknownMessageId or Rejected.

Meta
    Name:        Data transfer vendor refused
    Id:          datatransfer_vendor_refused
    Spec-Ref:    OCPP 2.0.1 and 2.1 Part 2 -P02 Data Transfer to the CSMS
    Tags:        ocpp2.0.1, ocpp2.1, datatransfer, wire-only
    Stations:    1
    Timeout:     120s
    Depends:
      - id:    chargingstation_boot_accepted
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS does not know the vendor of the message
    When  station "CP01" sends DataTransfer
          {"vendorId": "org.example.unknown", "messageId": "hello", "data": "text"}
    Then  the CSMS answers {"status": "<UnknownVendorId|UnknownMessageId|Rejected>"} within 10 seconds
          [P02.FR.06, P02.FR.07]

Teardown
    Disconnect station "CP01"
