# adaptercheck

```go
import "github.com/evcorehq/octane/cmd/octane/internal/adaptercheck"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package adaptercheck tests whether a control adapter keeps the control contract
(docs/control-contract/openapi.yaml, ADR 0035).

[Run] sends each operation of the contract, for a station and an id token of its
own, and requests that the contract forbids. It reads only the answers of the
adapter. It cannot see what the CSMS stored, and it says nothing about the
conformance of the CSMS.

## Reference

| Name | What it is |
| --- | --- |
| [`Result`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Result) | Result is the result of one request of the check. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Run) | Run sends the requests of the check to the adapter at address. |
| [`RunCommand`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#RunCommand) | RunCommand connects the station of the check to the CSMS at endpoint, asks the adapter for ClearCache, and checks that it arrives on the wire. |
| [`Status`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Status) | Status is the result of one request. |
| [`Works`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Works) | Works means that the adapter answered as the contract says. |
| [`NotSupported`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#NotSupported) | NotSupported means that the adapter cannot do the operation. |
| [`Breaks`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Breaks) | Breaks means that the answer breaks the contract. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Station) | Station is the identity of the station that the check registers. |
| [`ErrAddress`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#ErrAddress) | ErrAddress is returned by Run when the address of the adapter is not an absolute http or https URL. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Run]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/adaptercheck#Run
