# Authorize with a blocked idTag, blocked.
#
# OCPP 1.6 section 7.2 (AuthorizationStatus) defines Blocked as "the
# identifier has been blocked; not allowed for charging". When the CSMS
# holds an idTag with status Blocked and a station asks to authorize it,
# the CSMS must answer the Authorize request (section 4.1) with
# idTagInfo.status Blocked.
#
# The operator step provisions the idTag with status Blocked. With a
# control endpoint the adapter stores it in the CSMS; without one, a
# person must do it before the run.

Meta
    Name:        Authorize with an blocked idTag blocked
    Id:          authorize_idtag_blocked
    Spec-Ref:    OCPP-J 1.6 -4.1 Authorize, -7.2 AuthorizationStatus
    Tags:        ocpp1.6, authorize, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  blocked_idTag

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{blocked_idTag}" with status "Blocked"

Scenario: Station presents a blocked idTag; CSMS answers Blocked
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends Authorize with idTag "{blocked_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Blocked" within 30 seconds

Teardown
    Disconnect station "CP01"
