# ocpi230types

[![CI](https://github.com/evcorehq/ocpi230types/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi230types/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi230types.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi230types)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi230types?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi230types` holds the types of OCPI 2.3.0 Edition 2 in Go.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The library gives one Go type to each class, enum and base type that the
modules of OCPI 2.3.0 Edition 2 define. A constructor checks the rules that the
spec states and returns an error for each one that a value breaks.

The package is empty. The [plan](docs/plans/types-library.md) lists the work.
Today the repository holds its tooling and the test that reads the spec.

| It does | It never does, and where that lives |
| --- | --- |
| Define the types of Locations, Sessions, CDRs, Tariffs, Tokens and the other modules | Define Versions, Credentials and the response format: the 2.3.0 transport library |
| Check the values and report every broken rule | Read or write JSON: the 2.3.0 transport library |
| Work without any other piece | Know requests, URLs or PATCH: the 2.3.0 messages library |

Any project can use `ocpi230types` alone.

The spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), at
the tag `v2.3.0-ed2`.

## Requirements

- Go 1.26 or later.

## Dependencies

None. The library uses only the Go standard library.

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

The files in `testdata/spec` are unchanged copies of the OCPI specification,
copyright EVRoaming Foundation, under
[their own license](testdata/spec/SOURCE.md).
