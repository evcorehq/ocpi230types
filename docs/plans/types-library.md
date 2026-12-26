# Plan: the OCPI 2.3.0 types library

- Status: Accepted
- Date: 2026-12-25

**Goal:** one Go type for each object, class and enum that the modules of
OCPI 2.3.0 Edition 2 define, checked against the spec and its examples.

**Why now:** milestone M2 of the engine needs the 2.3.0 transport library, and
that library needs the base types of this one. The first release holds only
those types, so M2 does not wait for the rest.

**Exit gate:** a test reads the tables of the spec and finds every field and
every enum value in the Go code, with the same type, length and cardinality.
The constructors accept every official example of these types, except the ones
that break the spec's own tables (see [Known gaps](#known-gaps)).

**Source:** [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), tag
`v2.3.0-ed2`, commit `32a74ae`.

## Decisions

The maintainer confirmed these on 2026-12-25.

| # | Question | Decision | Reason |
| --- | --- | --- | --- |
| P1 | Where the JSON encoding lives | In the transport library. This library has no JSON code | See [Approaches](#approaches) |
| P2 | What happens to values that break the spec | The constructor refuses them and reports every broken rule. No option turns a rule off | Same rule as the OCPP libraries. The caller decides what to answer |
| P3 | JSON fields that the spec does not name | Not a question for this library: the plan of the transport library decides | Follows from P1. The spec forbids refusing them |
| P4 | PATCH requests | No partial types here. The code that receives a PATCH applies it to the stored object, then builds the result with the constructors of this library | One set of rules checks the final object. No second type for each class |
| P5 | Credentials, Versions and the response format | They go in the transport library: `Credentials`, `CredentialsRole`, `Version`, `Endpoint`, `InterfaceRole`, `ModuleID`, `VersionNumber` and the response envelope | The spec plan gives those chapters to the transport library |
| P6 | Order of the work | The types that M2 needs, then Locations for M4, then the rest | Each release unblocks one milestone |
| P7 | How the tests know the spec | Unchanged copies of the spec chapters and examples, in `testdata/spec`, with their copyright notice | The licence, CC BY-ND 4.0, allows unchanged copies |

## Scope

| Part of the spec | Classes | Enums |
| --- | --- | --- |
| Types | 3 | 1 |
| Locations | 17 | 15 |
| Tokens | 4 | 3 |
| Tariffs | 5 | 5 |
| Sessions | 2 | 3 |
| CDRs | 7 | 2 |
| Commands | 7 | 3 |
| Charging Profiles | 8 | 3 |
| Hub Client Info | 1 | 1 |
| Invoice Reconciliation | 1 | 0 |
| **Total** | **55**, with 323 fields | **36**, with 242 values |

Not in this library:

- request parameters, URLs and PATCH: `ocpi230messages`;
- JSON encoding, headers, pagination, status codes, Versions and Credentials:
  the transport library;
- cost calculation from a Tariff, and any rule that needs two objects from
  different requests: the engine modules;
- the optional modules Payments and Bookings.

## Approaches

| | Approach | For | Against |
| --- | --- | --- | --- |
| A | Checked, immutable classes that also read and write JSON | Each property name exists once. One library is enough to read an object | Differs from OCPP, where the transport library holds the JSON code |
| B | The split of OCPP: classes here, JSON code in the transport library | Same shape as `ocpp21types` and `ocpp21j`. This library stays free of any encoding | All 323 fields exist in both libraries. Every user that reads JSON needs the transport library |
| C | Plain structs with JSON tags and a `Validate` method | Roughly half the code | A caller can forget `Validate`, so an invalid object can reach the engine. Differs from every OCPP library |

**Decision: B.** The transport library can generate its JSON code from the
types, as `ocpp21j` does, so nobody writes the 323 fields twice by hand.

## Design

The names, constructors and errors follow `ocpp21types`, so the two families
read the same.

### Classes

```go
type EnergyContractFields struct {
    SupplierName String64  // supplier_name, string(64), 1
    ContractId   *String64 // contract_id, string(64), ?
}

type EnergyContract struct { /* unexported fields */ }

func NewEnergyContract(fields EnergyContractFields) (EnergyContract, error)

func (e EnergyContract) SupplierName() String64
func (e EnergyContract) ContractId() *String64
func (e EnergyContract) String() string
```

- The spec's cardinality sets the Go type: `1` is a value, `?` is a pointer,
  `*` and `+` are slices. An empty `+` list is refused.
- The Go name of a field is its spec name in camel case: `supplier_name` is
  `SupplierName`. The conformance test and the JSON code of the transport
  library both rely on it.
- An accessor returns a copy, so nothing changes a value after its
  constructor.
- A constructor cannot tell an empty string or `false` from a field that was
  missing in the JSON. The transport library checks that required fields are
  present.

### Base types

| Spec type | Go type | Rule |
| --- | --- | --- |
| `string(n)` | `String2` to `String5000`, 16 lengths, and `String` | Printable UTF-8, at most n characters |
| `CiString(n)` | `CiString2` to `CiString255`, 10 lengths, and `CiString` | Printable ASCII, at most n characters. `Equal` ignores case |
| `DateTime` | `DateTime` | Only the forms that the spec lists: UTC, with or without `Z`, at most 25 characters. `+00:00` is refused. Written with `Z` |
| `number` | `Number` | An exact decimal, never a `float64`, because it holds money and energy. Built from the text of a JSON number |
| `URL` | `URL` | At most 255 characters, with a scheme |
| `int`, `boolean` | `int`, `bool` | |

Every string type accepts `#NA`, which the spec allows in "a string field"
when a required value cannot be filled ("No data available").

### Enums

Each enum is a string type with one constant per value, `String` and
`Parse<Type>`.

- **enum (25):** `IsValid` reports whether the spec lists the value. Any other
  value is refused.
- **OpenEnum (11):** any value is accepted, as the spec requires. `IsKnown`
  reports whether the spec lists it. `ConnectorType` and `Capability` are two
  of them.

### Rules between fields

The constructor of each class checks these. The spec states every one.

| Class | Rule |
| --- | --- |
| `Location` | `publish_allowed_to` only when `publish` is false; `id` unique in `parking_places`; `uid` unique in `evses` |
| `EVSE` | At least one item in `connectors`; `id` unique in `connectors` |
| `Parking` | At least one item in `vehicle_types` |
| `PublishTokenType` | At least one of `uid`, `visual_number` and `group_id`; `uid` needs `type`; `visual_number` needs `issuer` |
| `Hours` | `regular_hours` if, and only if, `twentyfourseven` is false |
| `RegularHours` | `weekday` 1 to 7; the time format; `period_end` later than `period_begin` |
| `GeoLocation`, `AdditionalGeoLocation` | The format of `latitude` and `longitude` |
| `EnergySource` | `percentage` 0 to 100 |
| `TariffRestrictions` | The format of times and dates |
| `Tariff` | At least one item in `elements` |
| `TariffElement` | At least one item in `price_components`; with `reservation`, only `FLAT` and `TIME` price components |
| `CDR` | At least one item in `charging_periods`; a credit CDR needs `credit_reference_id`; any other CDR has an `id` of at most 36 characters; no dimension that the spec marks "Session Only" |
| `ChargingPeriod`, `SignedData` | At least one item in `dimensions` and in `signed_values` |
| `CdrDimension` | `STATE_OF_CHARGE` 0 to 100 |
| `StartSession` | `connector_id` needs `evse_uid` |
| `ChargingProfile`, `ChargingProfilePeriod` | At most one decimal in `min_charging_rate` and `limit` |

### Errors

A constructor returns a `*ValidationError` for each broken rule, joined. It
names the field, the rule in the words of the spec and the
section. It wraps `ErrEmptyValue` or `ErrInvalidValue`. The text gives the
length of a refused value, never the value: a Token `uid` identifies a driver.

## Known gaps

When the spec contradicts itself or is silent, the library enforces nothing
and records the gap in the godoc.

| Gap | What the library does |
| --- | --- |
| `cdr_example.json` has a Tariff without the required `tax_included` | A test records it as a known bad example |
| `location_put_example_add_evse.json` has a Connector without four required fields, and a number in `physical_reference` | The same |
| `tariff_put_example.json` has no `last_updated` | The same |
| `InvoiceReconciliationRecord.cdrs` holds CDR ids of 36 characters, but a credit CDR id has up to 39 | Follows the table: 36 |
| "Numbers use 4 decimals" does not say whether more are refused | Accepts more, and does not round |
| `int(5)` for the size of an `Image` is not defined | Checks no upper limit |
| Some fields have no length: the tax name, the tax account number and `apds_reference` | Checks only the characters |
| Country, currency and language codes point to ISO lists | Checks the length, not the list |

These are worth an issue on `ocpi/ocpi`, for the maintainer to open.

## Constraints

- Go 1.26, the standard library only, no entry in `go.mod`.
- Test levels, lint and the 90% coverage floor follow the engine's testing
  policy. There is no database, so there are no integration tests.
- Tests come first: write the test, watch it fail, then write the code.
- Each pull request has at most 500 changed lines and is squash merged. Two
  exceptions: the shared tooling, as in the engine repositories, and the
  copies of the spec, which nobody edits.
- With that limit, expect about 35 pull requests. This is an estimate from
  the size of `ocpp21types`.

## Tasks

Each task ends with `make check`, the godoc, `doc.go`, the README and a line
in `CHANGELOG.md`. A task larger than 500 lines becomes several pull requests,
split by class.

### Release v0.1.0: what M2 needs

- [x] **1. Tooling.** Copy the shared files of the engine repositories:
  Makefile, CI, lint, release scripts and policies. Write the README and
  AGENTS.md for this library.
  Check: `make check` passes on an empty package.
- [x] **2. Spec copies.** Add the chapters and the 61 examples to
  `testdata/spec`, with the tag, the commit and the copyright notice. Add a
  functional test that parses the tables and finds 55 classes, 323 fields, 36
  enums and 242 values.
- [x] **3. Errors and enums.** `ValidationError`, the two sentinel errors and the
  helper that parses an enum.
  Tests: `errors.Is` and `errors.As`; every broken rule is reported; the text
  never holds the refused value.
- [x] **4. Strings.** The `String` and `CiString` types.
  Tests: the limit counts characters, not bytes; control characters;
  non-ASCII in a `CiString`; `Equal`; `#NA` in a `CiString2`. Fuzz both.
- [x] **5. DateTime, Number and URL.**
  Tests: the six forms of the spec; `+00:00` refused; `0.1` stays `0.1`;
  `1e3` is 1000; an exponent such as `1e999999999` is refused before it uses
  memory. Fuzz all three.
- [x] **6. Types chapter.** `DisplayText`, `Price`, `TaxAmount`, `Role`.
- [x] **7. Business details.** `BusinessDetails`, `Image`, `ImageCategory`,
  which the Credentials object needs.
- [x] **8. Conformance test.** Compare the tables of task 2 with the fields of
  the Go types. Read the examples with a reader that exists only in the tests,
  which reports a missing required field, and pass them to the constructors.
  The test lists the classes still missing; the list only gets shorter, and
  task 18 removes it.

### Release v0.2.0: Locations, for M4

- [x] **9. Enums of Locations**, 14 left, and `TokenType`.
- [x] **10. Small classes:** positions, hours, energy mix, status schedule,
  `EVSEParking` and `PublishTokenType`.
- [x] **11. `Connector`, `EVSE`, `Parking` and `Location`.** Run every Location
  example.

### Release v0.3.0: the other modules

- [x] **12. Tokens**, with `ProfileType` from Sessions.
- [x] **13. Tariffs.** Run all the Tariff examples.
- [x] **14. Sessions**, with the classes it shares with CDRs: `CdrToken`,
  `ChargingPeriod`, `CdrDimension` and `AuthMethod`.
- [x] **15. CDRs.** Run the CDR example.
- [x] **16. Commands.**
- [x] **17. Charging Profiles, Hub Client Info and Invoice Reconciliation.**
- [x] **18. Exit gate.** Remove the list of missing classes from the
  conformance test. The constructors accept every example, apart from the
  known bad ones.

v1.0.0 follows when M4 has used the library with real Locations. The
maintainer signs each release tag.

## What else M2 needs

| What | Who |
| --- | --- |
| A repository for the 2.3.0 transport library. The spec plan names it `ocpi230http` | The maintainer creates it |
| The plan of that library, with the JSON code of these types, unknown fields and the benchmarks of decoding. The code can start when v0.1.0 is out | Next plan |
