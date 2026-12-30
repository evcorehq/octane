#:sdk Microsoft.NET.Sdk.Web
// SPDX-License-Identifier: MIT

// A control adapter for My CSMS. It needs .NET 10 or later, and nothing else.
// The guide "Build an adapter" on the OCTANE website explains each part.

using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Text.RegularExpressions;
using Microsoft.AspNetCore.Http.Features;

// region server
var builder = WebApplication.CreateSlimBuilder(args);
builder.WebHost.UseUrls($"http://{Settings.Address}");
var app = builder.Build();
app.Run(async context =>
{
    var response = context.Response;
    try
    {
        string? header = context.Request.Headers.Authorization;
        if (Settings.Token != "" && header != $"Bearer {Settings.Token}")
        {
            throw new Failure(401, "unauthorized", "wrong bearer token");
        }
        // The path as it was sent. ASP.NET decodes a part of the other one.
        var target = context.Features.GetRequiredFeature<IHttpRequestFeature>().RawTarget;
        string version = context.Request.Query["ocppVersion"].ToString();
        response.StatusCode = await Server.Route(context.Request.Method,
            target.Split('?')[0], version, await Server.Read(context.Request));
    }
    catch (Failure failure)
    {
        response.StatusCode = failure.Status;
        response.ContentType = "application/json";
        var content = new JsonObject { ["error"] = failure.Code, ["message"] = failure.Message };
        await response.WriteAsync(content.ToJsonString());
    }
});
app.Run();

static class Server
{
    /// <summary>Does the operation of a request, and returns the status of the answer.</summary>
    public static Task<int> Route(
        string method, string path, string version, JsonObject body)
    {
        // Split first and decode then: an id token may hold a slash.
        string[] parts = [.. path.Split('/').Select(Uri.UnescapeDataString)];
        return (method, parts) switch
        {
            ("PUT", ["", "v1", "stations", var id]) => Operations.RegisterStation(id, body),
            ("PUT", ["", "v1", "stations", var id, "boot-notification"]) =>
                Operations.SetBootNotification(id, body),
            ("POST", ["", "v1", "stations", var id, "commands", var action]) =>
                Operations.SendCommand(id, version, action, body),
            ("PUT", ["", "v1", "id-tokens", var id]) => Operations.ProvisionIdToken(id, body),
            _ => throw Failure.NotSupported($"this adapter has no {method} {path}"),
        };
    }

    public static async Task<JsonObject> Read(HttpRequest request)
    {
        try
        {
            return await JsonNode.ParseAsync(request.Body) as JsonObject
                ?? throw Failure.Invalid("the body is not a JSON object");
        }
        catch (JsonException error)
        {
            throw Failure.Invalid($"the body is not JSON: {error.Message}");
        }
    }

    public static void CheckMembers(JsonObject body, params string[] known)
    {
        foreach (var (member, _) in body)
        {
            if (!known.Contains(member))
            {
                throw Failure.Invalid($"{member}: the contract has no such member");
            }
        }
    }

    public static string Text(JsonObject body, string member) =>
        body[member] is JsonValue value && value.TryGetValue(out string? text) ? text : "";
}
// endregion

// region settings
static class Settings
{
    public static readonly string CsmsUrl =
        Environment.GetEnvironmentVariable("CSMS_API_URL")?.TrimEnd('/')
        ?? throw new InvalidOperationException("set CSMS_API_URL");
    public static readonly string CsmsKey = Get("CSMS_API_KEY", "");
    public static readonly string Token = Get("CONTROL_TOKEN", "");
    public static readonly string Address = Get("CONTROL_LISTEN_ADDRESS", "127.0.0.1:8100");

    static string Get(string name, string otherwise) =>
        Environment.GetEnvironmentVariable(name) ?? otherwise;
}
// endregion

// region errors
/// <summary>An error answer of the contract.</summary>
sealed class Failure(int status, string code, string message) : Exception(message)
{
    public int Status => status;
    public string Code => code;

    public static Failure Invalid(string message) => new(400, "invalid_request", message);
    public static Failure UnknownStation(string message) => new(404, "unknown_station", message);
    public static Failure NotSupported(string message) => new(501, "not_supported", message);
    public static Failure Refused(string message) => new(502, "csms_refused", message);
    public static Failure Unavailable(string message) => new(503, "csms_unavailable", message);
}
// endregion

// region csms
static class Csms
{
    static readonly HttpClient Http = new() { Timeout = TimeSpan.FromMinutes(1) };

    /// <summary>Calls the API of the CSMS, and gives each failure its meaning.</summary>
    public static async Task Call(HttpMethod method, string path, JsonObject body)
    {
        using var request = new HttpRequestMessage(method, Settings.CsmsUrl + path);
        request.Headers.Authorization = new("Bearer", Settings.CsmsKey);
        request.Content = new StringContent(body.ToJsonString(), Encoding.UTF8, "application/json");
        try
        {
            using var response = await Http.SendAsync(request);
            if (response.IsSuccessStatusCode)
            {
                return;
            }
            var status = (int)response.StatusCode;
            var answer = await response.Content.ReadAsStringAsync();
            var text = $"{method} {path}: HTTP {status}: {answer}";
            throw status == 404 ? Failure.UnknownStation(text) : Failure.Refused(text);
        }
        catch (Exception error) when (error is HttpRequestException or TaskCanceledException)
        {
            throw Failure.Unavailable($"{method} {path}: {error.Message}");
        }
    }
}
// endregion

static class Operations
{
    // region register
    // The 16 to 20 bytes of a password as hexadecimal digits, or its text.
    const string Password16 = @"^([0-9a-fA-F]{2}){16,20}\z";
    const string Password2x = @"^[a-zA-Z0-9*_=:+|@.-]{16,64}\z";

    public static async Task<int> RegisterStation(string station, JsonObject body)
    {
        Server.CheckMembers(body, "ocppVersion", "securityProfile", "basicAuthPassword",
            "serialNumber", "organizationName");
        var version = Server.Text(body, "ocppVersion");
        if (version is not ("1.6" or "2.0.1" or "2.1"))
        {
            throw Failure.Invalid("ocppVersion: want 1.6, 2.0.1 or 2.1");
        }
        if (body.ContainsKey("basicAuthPassword") && !Regex.IsMatch(
            Server.Text(body, "basicAuthPassword"), version == "1.6" ? Password16 : Password2x))
        {
            throw Failure.Invalid("basicAuthPassword: not valid in this version of OCPP");
        }
        if (body["securityProfile"] is { } profile && profile.ToJsonString() != "0")
        {
            throw Failure.NotSupported("My CSMS has no API for security profiles");
        }

        await Csms.Call(HttpMethod.Put, $"/stations/{Uri.EscapeDataString(station)}",
            new JsonObject { ["ocppVersion"] = version });
        return 204;
    }
    // endregion

    // region token
    static readonly string[] Statuses16 = ["Accepted", "Blocked", "Expired", "Invalid"];
    static readonly string[] Statuses2x =
    [
        .. Statuses16, "NoCredit", "NotAllowedTypeEVSE", "NotAtThisLocation",
        "NotAtThisTime", "Unknown",
    ];

    static readonly string[] Types201 =
        ["Central", "eMAID", "ISO14443", "ISO15693", "KeyCode", "Local", "MacAddress"];

    // An identifierString of OCPP 2.0.1 and 2.1.
    const string Identifier = @"^[a-zA-Z0-9*_=:+|@.-]+\z";

    // Each version of OCPP has its own rules for an id token.
    static void CheckToken(string token, JsonObject body)
    {
        var version = Server.Text(body, "ocppVersion");
        (int Max, string[] Statuses, string[] Members) rules = version switch
        {
            "1.6" => (20, Statuses16, ["parentIdTag"]),
            "2.0.1" => (36, Statuses2x, ["type", "groupIdToken"]),
            "2.1" => (255, Statuses2x, ["type", "groupIdToken", "account"]),
            _ => throw Failure.Invalid("ocppVersion: want 1.6, 2.0.1 or 2.1"),
        };
        Server.CheckMembers(body, ["ocppVersion", "status", "expiryDate", .. rules.Members]);
        if (!rules.Statuses.Contains(Server.Text(body, "status")))
        {
            throw Failure.Invalid($"status: want one of {string.Join(", ", rules.Statuses)}");
        }
        CheckId(version, rules.Max, token, Server.Text(body, "type"));
        if (body.TryGetPropertyValue("groupIdToken", out var value))
        {
            if (value is not JsonObject group)
            {
                throw Failure.Invalid("groupIdToken: want an object");
            }
            Server.CheckMembers(group, "idToken", "type");
            CheckId(version, rules.Max, Server.Text(group, "idToken"), Server.Text(group, "type"));
        }
    }

    static void CheckId(string version, int max, string token, string type)
    {
        if (token.Length < 1 || token.Length > max)
        {
            throw Failure.Invalid($"the id token: want 1 to {max} characters");
        }
        if (version != "1.6" && !Regex.IsMatch(token, Identifier))
        {
            throw Failure.Invalid("the id token: want an identifierString");
        }
        if (version == "2.0.1" && !Types201.Contains(type))
        {
            throw Failure.Invalid($"type: want one of {string.Join(", ", Types201)}");
        }
        if (version == "2.1" && type.Length is < 1 or > 20)
        {
            throw Failure.Invalid("type: want 1 to 20 characters");
        }
        // Its idToken is empty, so there is nothing to provision.
        if (type == "NoAuthorization")
        {
            throw Failure.Invalid("type: NoAuthorization has no id token");
        }
    }

    public static async Task<int> ProvisionIdToken(string token, JsonObject body)
    {
        CheckToken(token, body);
        foreach (var member in new[] { "parentIdTag", "groupIdToken", "account" })
        {
            if (body.ContainsKey(member))
            {
                throw Failure.NotSupported($"My CSMS has no API for {member}");
            }
        }

        // Every member goes along, also an empty one. So the values of an earlier
        // story do not stay.
        await Csms.Call(HttpMethod.Put, $"/tokens/{Uri.EscapeDataString(token)}", new JsonObject
        {
            ["status"] = body["status"]?.DeepClone(),
            ["type"] = body["type"]?.DeepClone(),
            ["expiryDate"] = body["expiryDate"]?.DeepClone(),
        });
        return 204;
    }
    // endregion

    // region command
    static readonly string[] Actions16 =
    [
        "CancelReservation", "CertificateSigned", "ChangeAvailability",
        "ChangeConfiguration", "ClearCache", "ClearChargingProfile", "DataTransfer",
        "DeleteCertificate", "ExtendedTriggerMessage", "GetCompositeSchedule",
        "GetConfiguration", "GetDiagnostics", "GetInstalledCertificateIds",
        "GetLocalListVersion", "GetLog", "InstallCertificate", "RemoteStartTransaction",
        "RemoteStopTransaction", "ReserveNow", "Reset", "SendLocalList",
        "SetChargingProfile", "SignedUpdateFirmware", "TriggerMessage",
        "UnlockConnector", "UpdateFirmware",
    ];
    static readonly string[] Actions201 =
    [
        "CancelReservation", "CertificateSigned", "ChangeAvailability", "ClearCache",
        "ClearChargingProfile", "ClearDisplayMessage", "ClearVariableMonitoring",
        "CostUpdated", "CustomerInformation", "DataTransfer", "DeleteCertificate",
        "GetBaseReport", "GetChargingProfiles", "GetCompositeSchedule",
        "GetDisplayMessages", "GetInstalledCertificateIds", "GetLocalListVersion",
        "GetLog", "GetMonitoringReport", "GetReport", "GetTransactionStatus",
        "GetVariables", "InstallCertificate", "PublishFirmware",
        "RequestStartTransaction", "RequestStopTransaction", "ReserveNow", "Reset",
        "SendLocalList", "SetChargingProfile", "SetDisplayMessage", "SetMonitoringBase",
        "SetMonitoringLevel", "SetNetworkProfile", "SetVariableMonitoring",
        "SetVariables", "TriggerMessage", "UnlockConnector", "UnpublishFirmware",
        "UpdateFirmware",
    ];
    static readonly string[] Actions21 =
    [
        .. Actions201,
        "AFRRSignal", "AdjustPeriodicEventStream", "ChangeTransactionTariff",
        "ClearDERControl", "ClearTariffs", "GetDERControl", "GetPeriodicEventStream",
        "GetTariffs", "NotifyAllowedEnergyTransfer", "NotifyWebPaymentStarted",
        "RequestBatterySwap", "SetDERControl", "SetDefaultTariff",
        "UpdateDynamicSchedule", "UsePriorityCharging",
    ];

    // Each version of OCPP has its own commands.
    static void CheckAction(string version, string action)
    {
        var actions = version switch
        {
            "1.6" => Actions16,
            "2.0.1" => Actions201,
            "2.1" => Actions21,
            _ => throw Failure.Invalid("ocppVersion: want 1.6, 2.0.1 or 2.1"),
        };
        if (!actions.Contains(action))
        {
            throw Failure.Invalid($"a CSMS sends no {action} in OCPP {version}");
        }
    }

    public static async Task<int> SendCommand(
        string station, string version, string action, JsonObject payload)
    {
        CheckAction(version, action);

        // My CSMS answers when the station has answered, and in a story the station
        // answers only after this call has ended. So wait a short time, in which an
        // early refusal arrives, and let the request go on in the background.
        var sent = Send();
        if (await Task.WhenAny(sent, Task.Delay(TimeSpan.FromSeconds(2))) == sent)
        {
            await sent;
        }
        return 202;

        async Task Send()
        {
            try
            {
                await Csms.Call(HttpMethod.Post,
                    $"/stations/{Uri.EscapeDataString(station)}/commands/{Uri.EscapeDataString(action)}",
                    payload);
            }
            catch (Failure failure)
            {
                Console.Error.WriteLine($"{action} for {station}: {failure.Message}");
                throw;
            }
        }
    }
    // endregion

    // region boot
    public static async Task<int> SetBootNotification(string station, JsonObject body)
    {
        Server.CheckMembers(body, "status", "interval");
        if (Server.Text(body, "status") is not ("Accepted" or "Pending" or "Rejected"))
        {
            throw Failure.Invalid("status: want Accepted, Pending or Rejected");
        }

        await Csms.Call(HttpMethod.Put,
            $"/stations/{Uri.EscapeDataString(station)}/boot-notification", body);
        return 204;
    }
    // endregion
}
