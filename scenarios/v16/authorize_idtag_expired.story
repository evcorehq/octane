# Authorize with an expired idTag, expired.
#
# OCPP 1.6 section 7.2 (AuthorizationStatus) defines Expired as "the
# identifier has expired; not allowed for charging". When the CSMS
# holds an idTag with status Expired and a station asks to authorize it,
# the CSMS must answer the Authorize request (section 4.1) with
# idTagInfo.status Expired.
#
# The operator step provisions the idTag with status Expired. With a
# control endpoint the adapter stores it in the CSMS; without one, a
# person must do it before the run.

Meta
    Name:        Authorize with an expired idTag expired
    Id:          authorize_idtag_expired
    Spec-Ref:    OCPP-J 1.6 -4.1 Authorize, -7.2 AuthorizationStatus
    Tags:        ocpp1.6, authorize, wire-only
    Stations:    1
    Timeout:     120s
    Parameters:  expired_idTag

Background
    Given the CSMS is reachable
    And   the operator has registered station "CP01"
    And   the operator has provisioned id token "{expired_idTag}" with status "Expired"

Scenario: Station presents an expired idTag; CSMS answers Expired
    When  station "CP01" connects to the CSMS
    Then  the OCPP-J handshake completes within 5 seconds

    When  station "CP01" sends BootNotification with reason "PowerUp"
    Then  the CSMS responds with status "Accepted" within 30 seconds

    When  station "CP01" sends Authorize with idTag "{expired_idTag}"
    Then  the CSMS responds to Authorize with idTagInfo.status "Expired" within 30 seconds

Teardown
    Disconnect station "CP01"
