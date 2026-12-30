# api

```go
import "github.com/evcorehq/octane/pkg/keywords/api"
```

Package api defines the public types and interfaces that every OCTANE keyword
library consumes. It is the contract surface between story authors, keyword
authors, and the runtime.

This package contains only type definitions, enumerations, and interface
contracts. It has no implementation logic, no third-party dependencies, and no
imports beyond the standard library.

The package reference also explains:

- [Core types](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#hdr-Core_types)
- [Layer and version enumerations](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#hdr-Layer_and_version_enumerations)
- [Runtime interfaces](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#hdr-Runtime_interfaces)

## Example

Write a keyword: a pattern, and the function that runs when a step matches it.
The names in the pattern are the names of the arguments. Add the keyword to the
story language with registry.Register.

```go
pause := api.Keyword{
    Pattern:     "station {station:string} takes a break of {time:duration}",
    Layer:       api.LayerDomain,
    OCPPVersion: api.OCPP16,
    Func: func(_ context.Context, state api.State, args api.Args) error {
        state.Logf("%s waits %s", args.String("station"), args.Duration("time"))

        return nil
    },
    Requirement: "",
}

// The registry makes the arguments from the text of the step.
state := mock.NewMockState()
err := pause.Func(context.Background(), state, api.NewArgs(map[string]any{
    "station": "CP01", "time": time.Minute,
}))
fmt.Println(state.Logs(), err)
```

Output:

```text
[CP01 waits 1m0s] <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`BrokenRequirements`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#BrokenRequirements) | BrokenRequirements returns the requirement of each RequirementError in the tree of err, in the order of the tree. |
| [`Args`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Args) | Args holds the named parameter values extracted by the pattern matcher when a step text is resolved against a keyword pattern. |
| [`NewArgs`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#NewArgs) | NewArgs creates an Args from the given key-value pairs. |
| [`Command`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Command) | Command is a request that the operator asks the CSMS to send to a station. |
| [`Controller`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Controller) | Controller is the control contract of ADR 0021, as keywords see it. |
| [`FleetIdentity`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#FleetIdentity) | FleetIdentity is a station of a fleet and the id token that its driver presents. |
| [`FleetServer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#FleetServer) | FleetServer runs a fleet of virtual charging stations next to the story (ADR 0032). |
| [`FleetStatus`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#FleetStatus) | FleetStatus counts what a fleet did. |
| [`Func`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Func) | Func is the function signature every keyword author implements. |
| [`IDToken`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#IDToken) | IDToken is what the CSMS stores about an id token. |
| [`Keyword`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Keyword) | Keyword is the registration record for a single keyword. |
| [`Layer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Layer) | Layer identifies the keyword library layer. |
| [`LayerPrimitive`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#LayerPrimitive) | LayerPrimitive marks transport-level keywords that are OCPP-version-agnostic (e.g., "open WebSocket to {url:string}", "wait {d:duration}"). |
| [`LayerDomain`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#LayerDomain) | LayerDomain marks OCPP-semantic keywords scoped to a specific OCPP version (e.g., "station {station:string} sends BootNotification with reason {reason:string}"). |
| [`MissingStepError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#MissingStepError) | MissingStepError says that a step has nothing to check, because an earlier step did not do its work: for example it waits for the answer to a message that no step could send. |
| [`OCPPVersion`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#OCPPVersion) | OCPPVersion identifies the OCPP protocol version a keyword targets. |
| [`ParseOCPPVersion`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ParseOCPPVersion) | ParseOCPPVersion returns the OCPPVersion whose OCPPVersion.String is text, and false when OCTANE has no such version. |
| [`OCPP16`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#OCPP16) | OCPP16 represents OCPP 1.6 (JSON / OCPP-J 1.6). |
| [`OCPP201`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#OCPP201) | OCPP201 represents OCPP 2.0.1 (JSON / OCPP-J 2.0.1). |
| [`OCPP21`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#OCPP21) | OCPP21 represents OCPP 2.1 (JSON / OCPP-J 2.1). |
| [`RequirementError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#RequirementError) | RequirementError is the error of a keyword that knows which requirement the CSMS broke, for example that an answer repeats the message id. |
| [`Security`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Security) | Security holds what a station needs to connect with a security profile of the OCPP 1.6 Security Whitepaper (ADR 0027, ADR 0028, ADR 0037, ADR 0041, ADR 0048). |
| [`State`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#State) | State is the runtime's surface as seen by keyword functions. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Station) | Station is the wire-I/O surface for a single charging station connection. |
| [`StationRegistration`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#StationRegistration) | StationRegistration is what the CSMS learns about a station when the operator registers it. |
| [`StationValue`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#StationValue) | StationValue is a concrete holder returned by State.Station. |
| [`SecurityProfileNone`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#SecurityProfileNone) | SecurityProfileNone is a connection without security. |
| [`SecurityProfileBasicAuth`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#SecurityProfileBasicAuth) | SecurityProfileBasicAuth is HTTP Basic authentication without TLS. |
| [`SecurityProfileTLS`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#SecurityProfileTLS) | SecurityProfileTLS is TLS with HTTP Basic authentication. |
| [`SecurityProfileClientCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#SecurityProfileClientCertificate) | SecurityProfileClientCertificate is TLS with a client certificate. |
| [`ErrInvalidSecurityProfile`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrInvalidSecurityProfile) | ErrInvalidSecurityProfile means a security profile is not 0 to 3. |
| [`ErrInvalidPassword`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrInvalidPassword) | ErrInvalidPassword means a station password has none of the forms of Security.StationPassword. |
| [`ErrInvalidStationID`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrInvalidStationID) | ErrInvalidStationID means a station identity is too long, or has a character that a connection URL or a user name cannot carry. |
| [`ErrInvalidStationCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrInvalidStationCertificate) | ErrInvalidStationCertificate means the subject of a station certificate has no commonName or no organizationName, so the CSMS cannot check whose certificate it is (OCPP 1.6 Security Whitepaper, A00.FR.404 and A00.FR.405). |
| [`ErrNotExpired`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrNotExpired) | ErrNotExpired means the validity period of ExpiredCertificate has not ended. |
| [`ErrSameStation`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrSameStation) | ErrSameStation means OtherCertificate has the commonName of StationCertificate, so it does not name another station. |
| [`ErrNotSupported`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrNotSupported) | ErrNotSupported marks a step that cannot run against the CSMS under test, because the control adapter cannot do the operator action the step needs (ADR 0021 answer "501 not_supported"). |
| [`ErrSetup`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#ErrSetup) | ErrSetup marks a step that could not do its work because the test setup is wrong, for example a control adapter that nobody can reach. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
