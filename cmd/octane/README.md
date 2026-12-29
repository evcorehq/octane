# octane

```sh
go install github.com/evcorehq/octane/cmd/octane@latest
```

Command octane is the OCTANE conformance test runner CLI.

It provides commands for running .story test suites against a CSMS (Charge
Station Management System), validating story files, listing registered keywords,
and managing the content-addressed result cache.

Usage:

```text
octane [--config path] [--no-cache] [--cache-dir dir] <cmd>
```

See "octane help \<command>" for details on each subcommand.

This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
