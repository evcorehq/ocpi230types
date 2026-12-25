# ocpi230types documentation

This folder holds the documents that do not fit in godoc.

| Path | What it holds |
| --- | --- |
| [adr/](adr/README.md) | Architecture decision records: one file per decision |
| [plans/](plans/types-library.md) | The plan of this library: its decisions, design and tasks |
| [testing.md](testing.md) | The testing policy: the test levels, what a change owes, and the tests of this repository |

## Engine decisions

The decisions of the engine as a whole live in
[ocpi-core](https://github.com/evcorehq/ocpi-core/tree/main/docs/adr).
These shape this repository:

| ADR | Title |
| --- | --- |
| [0002](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0002-latest-version-first.md) | OCPI 2.3.0, 2.2.1 and 2.1.1, latest version first |
| [0003](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0003-library-names-use-full-version-digits.md) | Library names use the full version digits |

A decision that concerns only this repository goes in [adr/](adr/README.md).
