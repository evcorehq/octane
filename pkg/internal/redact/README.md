# redact

```go
import "github.com/evcorehq/octane/pkg/internal/redact"
```

Only packages below `github.com/evcorehq/octane/pkg` can import this package.

Package redact removes credentials from OCPP messages and from free text, before
they reach a report.

It looks for the names of the fields that hold a credential, such as password
and idToken, for the configuration keys that do, such as AuthorizationKey, for
the user and the password of a URL, and for Authorization headers. Each
credential becomes [Placeholder].

## Reference

| Name | What it is |
| --- | --- |
| [`Endpoint`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Endpoint) | Endpoint returns the scheme and the host of a URL. |
| [`Frame`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Frame) | Frame scrubs a raw OCPP-J wire frame (a JSON byte slice) by replacing the values of credential-bearing fields with Placeholder and scrubbing the string values as Text does. |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Text) | Text scrubs free text, such as the message of a finding: tokens, the credentials of an Authorization header, the user and the password of a URL, and the credential fields of JSON that the text quotes. |
| [`Value`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Value) | Value returns value, which stands in the JSON field name, as Frame scrubs it. |
| [`Placeholder`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Placeholder) | Placeholder is the string that replaces any redacted value. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Placeholder]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/redact#Placeholder
