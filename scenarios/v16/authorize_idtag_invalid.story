# Authorize with an unknown idTag, invalid.
#
# OCPP 1.6 section 7.2 (AuthorizationStatus) defines Invalid as "the
# identifier is unknown; not allowed for charging". When a station asks
# the CSMS to authorize an idTag the CSMS does not know, the CSMS must
# answer the Authorize request (section 4.1) with idTagInfo.status
# Invalid, so the station does not start a transaction.
#
# The idTag in parameter unknown_idTag must not be known to the CSMS
# under test. The story needs no operator step for it.

Meta
    Name:        Authorize with an unknown idTag invalid
    Id:          authorize_idtag_invalid
    Spec-Ref:    OCPP-J 1.6 -4.1 Authorize, -7.2 AuthorizationStatus
    Tags:        ocpp1.6, authorize, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  unknown_idTag

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"

Scenario: Station presents an unknown idTag; CSMS answers Invalid
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends Authorize with idTag "{unknown_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Invalid" within 30 seconds

Teardown
    Disconnect station "CP01"
