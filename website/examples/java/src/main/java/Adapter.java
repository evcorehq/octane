// SPDX-License-Identifier: MIT

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.URLDecoder;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Set;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.node.ObjectNode;

/**
 * A control adapter for My CSMS. It needs Java 21 or later, and Jackson for JSON.
 *
 * <p>The guide "Build an adapter" on the OCTANE website explains each part.
 */
public final class Adapter {
  // region settings
  static final String CSMS_URL = System.getenv("CSMS_API_URL").replaceAll("/$", "");
  static final String CSMS_KEY = System.getenv().getOrDefault("CSMS_API_KEY", "");
  static final String TOKEN = System.getenv().getOrDefault("CONTROL_TOKEN", "");
  static final URI ADDRESS =
      URI.create("http://" + System.getenv().getOrDefault("CONTROL_LISTEN_ADDRESS", "127.0.0.1:8100"));

  static final JsonMapper JSON = new JsonMapper();
  static final HttpClient HTTP = HttpClient.newHttpClient();
  // endregion

  // region errors
  /** An error answer of the contract. */
  static final class Failure extends RuntimeException {
    final int status;
    final String code;

    Failure(int status, String code, String message) {
      super(message);
      this.status = status;
      this.code = code;
    }
  }

  static Failure invalid(String message) {
    return new Failure(400, "invalid_request", message);
  }

  static Failure unknownStation(String message) {
    return new Failure(404, "unknown_station", message);
  }

  static Failure notSupported(String message) {
    return new Failure(501, "not_supported", message);
  }

  static Failure refused(String message) {
    return new Failure(502, "csms_refused", message);
  }

  static Failure unavailable(String message) {
    return new Failure(503, "csms_unavailable", message);
  }
  // endregion

  // region csms
  /** Encodes an id for a path. An id token may hold a slash. */
  static String encode(String text) {
    return URLEncoder.encode(text, StandardCharsets.UTF_8).replace("+", "%20");
  }

  /** Calls the API of the CSMS, and gives each failure its meaning. */
  static void csms(String method, String path, ObjectNode body) {
    var request = HttpRequest.newBuilder(URI.create(CSMS_URL + path))
        .method(method, HttpRequest.BodyPublishers.ofString(body.toString()))
        .header("Content-Type", "application/json")
        .header("Authorization", "Bearer " + CSMS_KEY)
        .timeout(Duration.ofMinutes(1))
        .build();
    HttpResponse<String> response;
    try {
      response = HTTP.send(request, HttpResponse.BodyHandlers.ofString());
    } catch (IOException | InterruptedException error) {
      throw unavailable(method + " " + path + ": " + error);
    }
    int status = response.statusCode();
    if (status >= 200 && status < 300) {
      return;
    }
    String text = method + " " + path + ": HTTP " + status + ": " + response.body();
    throw status == 404 ? unknownStation(text) : refused(text);
  }
  // endregion

  // region register
  static int registerStation(String station, ObjectNode body) {
    checkMembers(body, "ocppVersion", "securityProfile", "basicAuthPassword",
        "serialNumber", "organizationName");
    String version = text(body, "ocppVersion");
    if (!Set.of("1.6", "2.0.1", "2.1").contains(version)) {
      throw invalid("ocppVersion: want 1.6, 2.0.1 or 2.1");
    }
    if (body.path("securityProfile").intValue(0) != 0) {
      throw notSupported("My CSMS has no API for security profiles");
    }

    csms("PUT", "/stations/" + encode(station),
        JSON.createObjectNode().put("ocppVersion", version));
    return 204;
  }
  // endregion

  // region token
  static final List<String> STATUSES_16 = List.of("Accepted", "Blocked", "Expired", "Invalid");
  static final List<String> STATUSES_2X = List.of("Accepted", "Blocked", "Expired", "Invalid",
      "NoCredit", "NotAllowedTypeEVSE", "NotAtThisLocation", "NotAtThisTime", "Unknown");

  static final List<String> TYPES_201 = List.of("Central", "eMAID", "ISO14443", "ISO15693",
      "KeyCode", "Local", "MacAddress");

  /** Each version of OCPP has its own rules for an id token. */
  static void checkToken(String token, ObjectNode body) {
    String version = text(body, "ocppVersion");
    int max;
    switch (version) {
      case "1.6":
        max = 20;
        checkMembers(body, "ocppVersion", "status", "expiryDate", "parentIdTag");
        break;
      case "2.0.1":
        max = 36;
        checkMembers(body, "ocppVersion", "status", "expiryDate", "type", "groupId");
        break;
      case "2.1":
        max = 255;
        checkMembers(body, "ocppVersion", "status", "expiryDate", "type", "groupId", "account");
        break;
      default:
        throw invalid("ocppVersion: want 1.6, 2.0.1 or 2.1");
    }
    if (token.length() > max) {
      throw invalid("the id token has more than " + max + " characters");
    }
    var statuses = version.equals("1.6") ? STATUSES_16 : STATUSES_2X;
    if (!statuses.contains(text(body, "status"))) {
      throw invalid("status: want one of " + statuses);
    }
    String type = text(body, "type");
    if (version.equals("2.0.1") && !TYPES_201.contains(type)) {
      throw invalid("type: want one of " + TYPES_201);
    }
    if (version.equals("2.1") && (type.isEmpty() || type.length() > 20)) {
      throw invalid("type: want 1 to 20 characters");
    }
  }

  static int provisionIdToken(String token, ObjectNode body) {
    checkToken(token, body);
    for (String member : List.of("parentIdTag", "groupId", "account")) {
      if (body.has(member)) {
        throw notSupported("My CSMS has no API for " + member);
      }
    }

    // Every member goes along, also an empty one. So the values of an earlier
    // story do not stay.
    var stored = JSON.createObjectNode();
    for (String member : List.of("status", "type", "expiryDate")) {
      stored.set(member, body.get(member));
    }
    csms("PUT", "/tokens/" + encode(token), stored);
    return 204;
  }
  // endregion

  // region command
  static int sendCommand(String station, String action, ObjectNode payload) {
    // My CSMS answers when the station has answered, and in a story the station
    // answers only after this call has ended. So wait a short time, in which an
    // early refusal arrives, and let the request go on in the background.
    var sent = CompletableFuture.runAsync(() -> {
      try {
        csms("POST", "/stations/" + encode(station) + "/commands/" + encode(action), payload);
      } catch (Failure failure) {
        System.err.println(action + " for " + station + ": " + failure.getMessage());
        throw failure;
      }
    }, Thread::startVirtualThread);

    try {
      sent.get(2, TimeUnit.SECONDS);
    } catch (TimeoutException | InterruptedException stillWaiting) {
      return 202;
    } catch (ExecutionException error) {
      if (error.getCause() instanceof Failure failure) {
        throw failure;
      }
      throw new IllegalStateException(error);
    }
    return 202;
  }
  // endregion

  // region boot
  static int setBootNotification(String station, ObjectNode body) {
    checkMembers(body, "status", "interval");
    if (!Set.of("Accepted", "Pending", "Rejected").contains(text(body, "status"))) {
      throw invalid("status: want Accepted, Pending or Rejected");
    }

    csms("PUT", "/stations/" + encode(station) + "/boot-notification", body);
    return 204;
  }
  // endregion

  // region server
  static void checkMembers(ObjectNode body, String... known) {
    for (String member : body.propertyNames()) {
      if (!List.of(known).contains(member)) {
        throw invalid(member + ": the contract has no such member");
      }
    }
  }

  static String text(ObjectNode body, String member) {
    return body.path(member).stringValue("");
  }

  static String decode(String part) {
    try {
      return URLDecoder.decode(part.replace("+", "%2B"), StandardCharsets.UTF_8);
    } catch (IllegalArgumentException error) {
      throw invalid(part + ": wrong encoding in the path");
    }
  }

  /** Does the operation of a request, and returns the status of the answer. */
  static int route(String method, String path, ObjectNode body) {
    // Split first and decode then: an id token may hold a slash.
    var parts = new ArrayList<String>();
    for (String part : path.split("/", -1)) {
      parts.add(decode(part));
    }
    if (parts.size() >= 4 && parts.get(1).equals("v1")) {
      String id = parts.get(3);
      String request = method + " " + parts.get(2)
          + (parts.size() > 4 ? " " + parts.get(4) : "") + " " + parts.size();
      switch (request) {
        case "PUT stations 4":
          return registerStation(id, body);
        case "PUT stations boot-notification 5":
          return setBootNotification(id, body);
        case "POST stations commands 6":
          return sendCommand(id, parts.get(5), body);
        case "PUT id-tokens 4":
          return provisionIdToken(id, body);
        default:
          break;
      }
    }
    throw notSupported("this adapter has no " + method + " " + path);
  }

  static ObjectNode read(HttpExchange exchange) throws IOException {
    JsonNode body;
    try {
      body = JSON.readTree(exchange.getRequestBody().readAllBytes());
    } catch (JacksonException error) {
      throw invalid("the body is not JSON: " + error.getOriginalMessage());
    }
    if (body instanceof ObjectNode object) {
      return object;
    }
    throw invalid("the body is not a JSON object");
  }

  static void answer(HttpExchange exchange) throws IOException {
    int status;
    byte[] content = {};
    try {
      String header = exchange.getRequestHeaders().getFirst("Authorization");
      if (!TOKEN.isEmpty() && !("Bearer " + TOKEN).equals(header)) {
        throw new Failure(401, "unauthorized", "wrong bearer token");
      }
      status = route(exchange.getRequestMethod(), exchange.getRequestURI().getRawPath(),
          read(exchange));
    } catch (Failure failure) {
      status = failure.status;
      content = JSON.writeValueAsBytes(JSON.createObjectNode()
          .put("error", failure.code).put("message", failure.getMessage()));
    }
    exchange.getResponseHeaders().set("Content-Type", "application/json");
    exchange.sendResponseHeaders(status, content.length == 0 ? -1 : content.length);
    exchange.getResponseBody().write(content);
    exchange.close();
  }

  public static void main(String[] args) throws IOException {
    var server = HttpServer.create(new InetSocketAddress(ADDRESS.getHost(), ADDRESS.getPort()), 0);
    server.setExecutor(Executors.newVirtualThreadPerTaskExecutor());
    server.createContext("/", Adapter::answer);
    server.start();
    System.out.println("control adapter on " + ADDRESS);
  }
  // endregion
}
