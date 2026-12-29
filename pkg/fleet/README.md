# fleet

```go
import "github.com/evcorehq/octane/pkg/fleet"
```

Package fleet is the client for a fleet of virtual charging stations (ADR 0032).

The program vevse of github.com/evcorehq/virtual-evse runs the stations and
serves the API over gRPC. A story starts a fleet to test the CSMS while other
stations charge. The result of the fleet never decides a story.

## Example

The CSMS must know these stations and id tokens before the fleet starts.

```go
client, err := fleet.New("localhost:50051", "ws://host.docker.internal:9210/")
if err != nil {
    fmt.Println(err)

    return
}

for _, identity := range client.Identities(2) {
    fmt.Println(identity.StationID, identity.IDToken)
}

fmt.Println(client.Close())
```

Output:

```text
fleet001 EC000001
fleet002 EC000002
<nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Client`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/fleet#Client) | Client implements api.FleetServer with the gRPC API of vevse serve. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/fleet#New) | New returns a client for the server at endpoint, such as "localhost:50051". |
| [`ErrInvalidEndpoint`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/fleet#ErrInvalidEndpoint) | ErrInvalidEndpoint is returned by New for an endpoint that is no host and port, or without the URL of the CSMS. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/fleet).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
