// SPDX-License-Identifier: MIT

//! A control adapter for My CSMS. The guide "Build an adapter" on the OCTANE
//! website explains each part.

use std::{env, sync::Arc, time::Duration};

use axum::{
    Router,
    body::Bytes,
    extract::State,
    http::{HeaderMap, Method, StatusCode, Uri, header},
    response::{IntoResponse, Response},
};
use percent_encoding::{NON_ALPHANUMERIC, percent_decode_str, utf8_percent_encode};
use serde_json::{Map, Value, json};

type Body = Map<String, Value>;

// region settings
struct Adapter {
    csms_url: String,
    csms_key: String,
    token: String,
    http: reqwest::Client,
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let setting = |name: &str| env::var(name).unwrap_or_default();
    let adapter = Arc::new(Adapter {
        csms_url: env::var("CSMS_API_URL")?.trim_end_matches('/').into(),
        csms_key: setting("CSMS_API_KEY"),
        token: setting("CONTROL_TOKEN"),
        http: reqwest::Client::builder()
            .timeout(Duration::from_secs(60))
            .build()?,
    });
    let address = env::var("CONTROL_LISTEN_ADDRESS").unwrap_or("127.0.0.1:8100".into());

    let listener = tokio::net::TcpListener::bind(&address).await?;
    println!("control adapter on http://{address}");
    axum::serve(listener, Router::new().fallback(answer).with_state(adapter)).await?;
    Ok(())
}
// endregion

// region errors
/// An error answer of the contract.
#[derive(Debug)]
struct Failure {
    status: StatusCode,
    code: &'static str,
    message: String,
}

impl Failure {
    fn new(status: StatusCode, code: &'static str, message: impl Into<String>) -> Self {
        let message = message.into();
        Self {
            status,
            code,
            message,
        }
    }
    fn invalid(message: impl Into<String>) -> Self {
        Self::new(StatusCode::BAD_REQUEST, "invalid_request", message)
    }
    fn unknown_station(message: impl Into<String>) -> Self {
        Self::new(StatusCode::NOT_FOUND, "unknown_station", message)
    }
    fn not_supported(message: impl Into<String>) -> Self {
        Self::new(StatusCode::NOT_IMPLEMENTED, "not_supported", message)
    }
    fn refused(message: impl Into<String>) -> Self {
        Self::new(StatusCode::BAD_GATEWAY, "csms_refused", message)
    }
    fn unavailable(message: impl Into<String>) -> Self {
        Self::new(StatusCode::SERVICE_UNAVAILABLE, "csms_unavailable", message)
    }
}

impl IntoResponse for Failure {
    fn into_response(self) -> Response {
        let body = json!({"error": self.code, "message": self.message});
        (self.status, axum::Json(body)).into_response()
    }
}
// endregion

// region csms
/// Encodes an id for a path. An id token may hold a slash.
fn encode(text: &str) -> String {
    utf8_percent_encode(text, NON_ALPHANUMERIC).to_string()
}

impl Adapter {
    /// Calls the API of the CSMS, and gives each failure its meaning.
    async fn csms(&self, method: Method, path: &str, body: &Value) -> Result<(), Failure> {
        let unavailable = |error| Failure::unavailable(format!("{method} {path}: {error:?}"));
        let response = self
            .http
            .request(method.clone(), format!("{}{path}", self.csms_url))
            .bearer_auth(&self.csms_key)
            .header(header::CONTENT_TYPE, "application/json")
            .body(body.to_string())
            .send()
            .await
            .map_err(unavailable)?;
        let status = response.status();
        if status.is_success() {
            return Ok(());
        }
        let answer = response.text().await.map_err(unavailable)?;
        let text = format!("{method} {path}: HTTP {}: {answer}", status.as_u16());
        Err(match status {
            StatusCode::NOT_FOUND => Failure::unknown_station(text),
            _ => Failure::refused(text),
        })
    }
}
// endregion

// region register
/// Whether each character is one of an identifierString or a passwordString of OCPP 2.x.
fn is_identifier(text: &str) -> bool {
    text.chars()
        .all(|c| c.is_ascii_alphanumeric() || "*-_=:+|@.".contains(c))
}

/// Whether a password is its 16 to 20 bytes as hexadecimal digits in OCPP 1.6, or a
/// text of 16 to 64 characters in OCPP 2.x.
fn is_password(version: &str, password: &str) -> bool {
    match version {
        "1.6" => {
            matches!(password.len(), 32 | 34 | 36 | 38 | 40)
                && password.chars().all(|c| c.is_ascii_hexdigit())
        }
        _ => (16..=64).contains(&password.len()) && is_identifier(password),
    }
}

impl Adapter {
    async fn register_station(&self, station: &str, body: &Body) -> Result<StatusCode, Failure> {
        check_members(
            body,
            &[
                "ocppVersion",
                "securityProfile",
                "basicAuthPassword",
                "serialNumber",
                "organizationName",
            ],
        )?;
        let version = text(body, "ocppVersion");
        if !["1.6", "2.0.1", "2.1"].contains(&version) {
            return Err(Failure::invalid("ocppVersion: want 1.6, 2.0.1 or 2.1"));
        }
        if body.contains_key("basicAuthPassword")
            && !is_password(version, text(body, "basicAuthPassword"))
        {
            return Err(Failure::invalid(
                "basicAuthPassword: not valid in this version of OCPP",
            ));
        }
        if body
            .get("securityProfile")
            .is_some_and(|profile| *profile != 0)
        {
            return Err(Failure::not_supported(
                "My CSMS has no API for security profiles",
            ));
        }

        let path = format!("/stations/{}", encode(station));
        self.csms(Method::PUT, &path, &json!({"ocppVersion": version}))
            .await?;
        Ok(StatusCode::NO_CONTENT)
    }
}
// endregion

// region token
const STATUSES_16: &[&str] = &["Accepted", "Blocked", "Expired", "Invalid"];
const STATUSES_2X: &[&str] = &[
    "Accepted",
    "Blocked",
    "Expired",
    "Invalid",
    "NoCredit",
    "NotAllowedTypeEVSE",
    "NotAtThisLocation",
    "NotAtThisTime",
    "Unknown",
];
const TYPES_201: &[&str] = &[
    "Central",
    "eMAID",
    "ISO14443",
    "ISO15693",
    "KeyCode",
    "Local",
    "MacAddress",
];

/// Each version of OCPP has its own rules for an id token.
fn check_token(token: &str, body: &Body) -> Result<(), Failure> {
    let version = text(body, "ocppVersion");
    let (max, statuses, members) = match version {
        "1.6" => (20, STATUSES_16, &["parentIdTag"][..]),
        "2.0.1" => (36, STATUSES_2X, &["type", "groupIdToken"][..]),
        "2.1" => (255, STATUSES_2X, &["type", "groupIdToken", "account"][..]),
        _ => return Err(Failure::invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")),
    };
    check_members(
        body,
        &[&["ocppVersion", "status", "expiryDate"], members].concat(),
    )?;
    if !statuses.contains(&text(body, "status")) {
        return Err(Failure::invalid(format!(
            "status: want one of {statuses:?}"
        )));
    }
    check_id(version, max, token, text(body, "type"))?;
    if let Some(group) = body.get("groupIdToken") {
        let Some(group) = group.as_object() else {
            return Err(Failure::invalid("groupIdToken: want an object"));
        };
        check_members(group, &["idToken", "type"])?;
        check_id(version, max, text(group, "idToken"), text(group, "type"))?;
    }
    Ok(())
}

fn check_id(version: &str, max: usize, token: &str, kind: &str) -> Result<(), Failure> {
    if !(1..=max).contains(&token.chars().count()) {
        return Err(Failure::invalid(format!(
            "the id token: want 1 to {max} characters"
        )));
    }
    if version != "1.6" && !is_identifier(token) {
        return Err(Failure::invalid("the id token: want an identifierString"));
    }
    if version == "2.0.1" && !TYPES_201.contains(&kind) {
        return Err(Failure::invalid(format!("type: want one of {TYPES_201:?}")));
    }
    if version == "2.1" && !(1..=20).contains(&kind.chars().count()) {
        return Err(Failure::invalid("type: want 1 to 20 characters"));
    }
    // Its idToken is empty, so there is nothing to provision.
    if kind == "NoAuthorization" {
        return Err(Failure::invalid("type: NoAuthorization has no id token"));
    }
    Ok(())
}

impl Adapter {
    async fn provision_id_token(&self, token: &str, body: &Body) -> Result<StatusCode, Failure> {
        check_token(token, body)?;
        for member in ["parentIdTag", "groupIdToken", "account"] {
            if body.contains_key(member) {
                return Err(Failure::not_supported(format!(
                    "My CSMS has no API for {member}"
                )));
            }
        }

        // Every member goes along, also an empty one. So the values of an
        // earlier story do not stay.
        let stored = json!({
            "status": body.get("status"),
            "type": body.get("type"),
            "expiryDate": body.get("expiryDate"),
        });
        let path = format!("/tokens/{}", encode(token));
        self.csms(Method::PUT, &path, &stored).await?;
        Ok(StatusCode::NO_CONTENT)
    }
}
// endregion

// region command
const ACTIONS_16: &[&str] = &[
    "CancelReservation",
    "CertificateSigned",
    "ChangeAvailability",
    "ChangeConfiguration",
    "ClearCache",
    "ClearChargingProfile",
    "DataTransfer",
    "DeleteCertificate",
    "ExtendedTriggerMessage",
    "GetCompositeSchedule",
    "GetConfiguration",
    "GetDiagnostics",
    "GetInstalledCertificateIds",
    "GetLocalListVersion",
    "GetLog",
    "InstallCertificate",
    "RemoteStartTransaction",
    "RemoteStopTransaction",
    "ReserveNow",
    "Reset",
    "SendLocalList",
    "SetChargingProfile",
    "SignedUpdateFirmware",
    "TriggerMessage",
    "UnlockConnector",
    "UpdateFirmware",
];
const ACTIONS_201: &[&str] = &[
    "CancelReservation",
    "CertificateSigned",
    "ChangeAvailability",
    "ClearCache",
    "ClearChargingProfile",
    "ClearDisplayMessage",
    "ClearVariableMonitoring",
    "CostUpdated",
    "CustomerInformation",
    "DataTransfer",
    "DeleteCertificate",
    "GetBaseReport",
    "GetChargingProfiles",
    "GetCompositeSchedule",
    "GetDisplayMessages",
    "GetInstalledCertificateIds",
    "GetLocalListVersion",
    "GetLog",
    "GetMonitoringReport",
    "GetReport",
    "GetTransactionStatus",
    "GetVariables",
    "InstallCertificate",
    "PublishFirmware",
    "RequestStartTransaction",
    "RequestStopTransaction",
    "ReserveNow",
    "Reset",
    "SendLocalList",
    "SetChargingProfile",
    "SetDisplayMessage",
    "SetMonitoringBase",
    "SetMonitoringLevel",
    "SetNetworkProfile",
    "SetVariableMonitoring",
    "SetVariables",
    "TriggerMessage",
    "UnlockConnector",
    "UnpublishFirmware",
    "UpdateFirmware",
];
/// The commands that OCPP 2.1 has and OCPP 2.0.1 has not.
const NEW_ACTIONS_21: &[&str] = &[
    "AFRRSignal",
    "AdjustPeriodicEventStream",
    "ChangeTransactionTariff",
    "ClearDERControl",
    "ClearTariffs",
    "GetDERControl",
    "GetPeriodicEventStream",
    "GetTariffs",
    "NotifyAllowedEnergyTransfer",
    "NotifyWebPaymentStarted",
    "RequestBatterySwap",
    "SetDERControl",
    "SetDefaultTariff",
    "UpdateDynamicSchedule",
    "UsePriorityCharging",
];

/// Each version of OCPP has its own commands.
fn check_action(version: &str, action: &str) -> Result<(), Failure> {
    let known = match version {
        "1.6" => ACTIONS_16.contains(&action),
        "2.0.1" => ACTIONS_201.contains(&action),
        "2.1" => ACTIONS_201.contains(&action) || NEW_ACTIONS_21.contains(&action),
        _ => return Err(Failure::invalid("ocppVersion: want 1.6, 2.0.1 or 2.1")),
    };
    if !known {
        return Err(Failure::invalid(format!(
            "a CSMS sends no {action} in OCPP {version}"
        )));
    }
    Ok(())
}

impl Adapter {
    async fn send_command(
        self: Arc<Self>,
        station: String,
        version: &str,
        action: String,
        payload: Body,
    ) -> Result<StatusCode, Failure> {
        check_action(version, &action)?;

        // My CSMS answers when the station has answered, and in a story the
        // station answers only after this call has ended. So wait a short time,
        // in which an early refusal arrives, and let the request go on in the
        // background.
        let sent = tokio::spawn(async move {
            let path = format!(
                "/stations/{}/commands/{}",
                encode(&station),
                encode(&action)
            );
            let result = self.csms(Method::POST, &path, &payload.into()).await;
            if let Err(failure) = &result {
                eprintln!("{action} for {station}: {}", failure.message);
            }
            result
        });
        if let Ok(Ok(result)) = tokio::time::timeout(Duration::from_secs(2), sent).await {
            result?;
        }
        Ok(StatusCode::ACCEPTED)
    }
}
// endregion

// region boot
impl Adapter {
    async fn set_boot_notification(
        &self,
        station: &str,
        body: Body,
    ) -> Result<StatusCode, Failure> {
        check_members(&body, &["status", "interval"])?;
        if !["Accepted", "Pending", "Rejected"].contains(&text(&body, "status")) {
            return Err(Failure::invalid(
                "status: want Accepted, Pending or Rejected",
            ));
        }

        let path = format!("/stations/{}/boot-notification", encode(station));
        self.csms(Method::PUT, &path, &body.into()).await?;
        Ok(StatusCode::NO_CONTENT)
    }
}
// endregion

// region server
fn check_members(body: &Body, known: &[&str]) -> Result<(), Failure> {
    match body.keys().find(|member| !known.contains(&member.as_str())) {
        Some(member) => Err(Failure::invalid(format!(
            "{member}: the contract has no such member"
        ))),
        None => Ok(()),
    }
}

fn text<'a>(body: &'a Body, member: &str) -> &'a str {
    body.get(member).and_then(Value::as_str).unwrap_or_default()
}

/// Does the operation of a request, and returns the status of the answer.
async fn answer(
    State(adapter): State<Arc<Adapter>>,
    method: Method,
    uri: Uri,
    headers: HeaderMap,
    body: Bytes,
) -> Result<StatusCode, Failure> {
    let header = headers
        .get(header::AUTHORIZATION)
        .and_then(|value| value.to_str().ok());
    if !adapter.token.is_empty() && header != Some(&format!("Bearer {}", adapter.token)) {
        return Err(Failure::new(
            StatusCode::UNAUTHORIZED,
            "unauthorized",
            "wrong bearer token",
        ));
    }
    let body = match serde_json::from_slice(&body) {
        Ok(Value::Object(body)) => body,
        Ok(_) => return Err(Failure::invalid("the body is not a JSON object")),
        Err(error) => return Err(Failure::invalid(format!("the body is not JSON: {error}"))),
    };

    // Split first and decode then: an id token may hold a slash.
    let parts = uri
        .path()
        .split('/')
        .map(|part| percent_decode_str(part).decode_utf8().map(String::from))
        .collect::<Result<Vec<_>, _>>()
        .map_err(|error| Failure::invalid(format!("wrong encoding in the path: {error}")))?;
    let parts: Vec<&str> = parts.iter().map(String::as_str).collect();
    match (method.as_str(), parts.as_slice()) {
        ("PUT", ["", "v1", "stations", station]) => adapter.register_station(station, &body).await,
        ("PUT", ["", "v1", "stations", station, "boot-notification"]) => {
            adapter.set_boot_notification(station, body).await
        }
        ("POST", ["", "v1", "stations", station, "commands", action]) => {
            // A version has no character that a query encodes.
            let version = uri
                .query()
                .unwrap_or_default()
                .split('&')
                .find_map(|part| part.strip_prefix("ocppVersion="))
                .unwrap_or_default();
            adapter
                .clone()
                .send_command(station.to_string(), version, action.to_string(), body)
                .await
        }
        ("PUT", ["", "v1", "id-tokens", token]) => adapter.provision_id_token(token, &body).await,
        _ => Err(Failure::not_supported(format!(
            "this adapter has no {method} {uri}"
        ))),
    }
}
// endregion
