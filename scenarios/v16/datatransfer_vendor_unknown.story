# DataTransfer for an unknown vendor.
#
# A station uses DataTransfer for functions that OCPP does not define
# (OCPP 1.6 sections 3.12 and 4.3). The vendorId names the
# vendor-specific implementation. When the recipient has no
# implementation for that vendorId, it SHALL answer with status
# UnknownVendorId and no data (section 4.3; section 7.23,
# DataTransferStatus).
#
# The story sends a DataTransfer with the vendorId
# "org.example.octane.unknown", which no CSMS implements, and expects
# UnknownVendorId.

Meta
    Name:        DataTransfer for an unknown vendor
    Id:          datatransfer_vendor_unknown
    Spec-Ref:    OCPP-J 1.6 -4.3 DataTransfer, -7.23 DataTransferStatus
    Tags:        ocpp1.6, datatransfer, wire-only
    Stations:    1
    Timeout:     120s

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: Station sends DataTransfer for a vendor the CSMS does not know
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends DataTransfer with vendorId "org.example.octane.unknown"
    Then  the CSMS responds to DataTransfer with status "UnknownVendorId" within 30 seconds

Teardown
    Disconnect station "CP01"
