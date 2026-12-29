# transport

```go
import "github.com/evcorehq/octane/pkg/transport"
```

Package transport provides the WebSocket client used by OCTANE to simulate OCPP
charging stations. It wraps github.com/coder/websocket (ADR 0003) and exposes a
single [Station] interface that keyword authors call without coupling to a
specific WebSocket implementation.

TLS verification is always on (constitution principle X).

All randomness and clocks consumed by callers of this package must be injected
via the engine primitives in pkg/engine/clock and pkg/engine/rand (constitution
principle IV). This package does not call time.Now() or math/rand directly.

## Example

Connect a station to a CSMS and exchange one message. The CSMS of this example
sends each message back.

```go
csms := httptest.NewServer(http.HandlerFunc(
    func(writer http.ResponseWriter, request *http.Request) {
        conn, err := websocket.Accept(writer, request,
            &websocket.AcceptOptions{Subprotocols: []string{"ocpp1.6"}})
        if err != nil {
            return
        }

        kind, text, err := conn.Read(request.Context())
        if err == nil {
            _ = conn.Write(request.Context(), kind, text)
        }

        _, _, _ = conn.Read(request.Context()) // until the station closes
    },
))
defer csms.Close()

ctx := context.Background()
address := "ws" + strings.TrimPrefix(csms.URL, "http") + "/CP01"

station, err := transport.Dial(ctx, address, transport.DialOptions{
    Subprotocols: []string{"ocpp1.6"},
})
if err != nil {
    fmt.Println(err)

    return
}

defer func() { _ = station.Close() }()

err = station.SendText(ctx, []byte(`["any JSON array"]`))
if err != nil {
    fmt.Println(err)

    return
}

answer, err := station.ExpectText(ctx)
fmt.Println(string(answer), err)
fmt.Println(station.IsOpen())
```

Output:

```text
["any JSON array"] <nil>
true
```

## DialOptions

| Field | Type | What it holds |
| --- | --- | --- |
| `Subprotocols` | `[]string` | Subprotocols lists the OCPP subprotocols to offer in the Sec-WebSocket-Protocol header, in preference order. Typical values: "ocpp1.6". If the CSMS selects a protocol not in this list, or omits the Sec-WebSocket-Protocol response header entirely, Dial returns [SubprotocolMismatchError]. |
| `TLSConfig` | `*tls.Config` | TLSConfig overrides the default TLS configuration. Nil means use the system default (full chain verification enabled). |
| `BasicAuth` | `*BasicAuth` | BasicAuth, when not nil, sends an Authorization header with the upgrade request (OCPP 1.6 Security Whitepaper, section 2.3). |
| `MaxFrameBytes` | `int64` | MaxFrameBytes is the maximum inbound WebSocket message size in bytes. Zero means use the default (1 MiB). Frames that exceed this limit cause \[Expect\] to return [FrameTooLargeError]. |
| `HandshakeTimeout` | `time.Duration` | HandshakeTimeout limits the time allowed for the WebSocket upgrade. Zero means use the default (30 seconds). |

## Reference

| Name | What it is |
| --- | --- |
| [`ProbeTLS`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#ProbeTLS) | ProbeTLS opens a TLS connection to the host of rawURL, a wss URL, closes it, and returns what the handshake agreed on. |
| [`BasicAuth`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#BasicAuth) | BasicAuth holds the credentials of HTTP Basic authentication. |
| [`DialOptions`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#DialOptions) | DialOptions configures a Dial call. |
| [`FrameTooLargeError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#FrameTooLargeError) | FrameTooLargeError is returned by Expect when an inbound frame exceeds the configured DialOptions.MaxFrameBytes limit. |
| [`Handle`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#Handle) | Handle is the concrete Station returned by Dial. |
| [`Dial`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#Dial) | Dial opens a WebSocket connection to rawURL and returns a Station handle. |
| [`InvalidMessageError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#InvalidMessageError) | InvalidMessageError is returned by Expect and ExpectText, in the place of a frame, for a WebSocket message that cannot be an OCPP-J message: a binary message, or a text that is not one JSON array (OCPP-J 1.6 sections 4.1 and 4.1.2). |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#Station) | Station is a live WebSocket connection to a simulated OCPP charging station. |
| [`StationClosedError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#StationClosedError) | StationClosedError is returned by Send or Expect when the Station has already been closed. |
| [`SubprotocolMismatchError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#SubprotocolMismatchError) | SubprotocolMismatchError is returned by Dial when the CSMS's WebSocket upgrade response selects a subprotocol not in the requested list, or omits the header entirely. |
| [`TLSValidationError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#TLSValidationError) | TLSValidationError is returned by Dial when the TLS handshake fails due to certificate validation (expired cert, untrusted CA, hostname mismatch). |
| [`UpgradeRefusedError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#UpgradeRefusedError) | UpgradeRefusedError is returned by Dial when the CSMS answered the upgrade request with an HTTP status other than 101 Switching Protocols. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[FrameTooLargeError]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#FrameTooLargeError
[Station]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#Station
[SubprotocolMismatchError]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/transport#SubprotocolMismatchError
