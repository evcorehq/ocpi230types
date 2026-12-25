# Plan: the OCPI 2.3.0 types library

- Status: Proposed
- Date: 2026-12-25

**Goal:** one Go type for each object, class and enum that the modules of
OCPI 2.3.0 Edition 2 define, checked against the spec and its examples.

**Why now:** milestone M2 of the engine needs the 2.3.0 transport library, and
that library needs the base types of this one. The first release holds only
those types, so M2 does not wait for the rest.

**Exit gate:** a test reads the tables of the spec and finds every field and
every enum value in the Go code, with the same type, length and cardinality.
Every official example of these types decodes and encodes back to the same
JSON, except the ones that break the spec's own tables (see
[Known gaps](#known-gaps)).

**Source:** [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), tag
`v2.3.0-ed2`, commit `32a74ae`.

## Decisions to confirm

The maintainer confirmed P1 on 2026-12-25. The others are proposals until the
maintainer accepts this plan.

| # | Question | Decision or proposal | Reason |
| --- | --- | --- | --- |
| P1 | Where the JSON encoding lives | Confirmed. In this library: each type has `MarshalJSON` and `UnmarshalJSON` | See [Approaches](#approaches) |
| P2 | What happens to received data that breaks the spec | Decoding fails and reports every broken rule with its path, such as `evses[0].connectors[1].max_voltage` | Same rule as the OCPP libraries. The caller decides what to answer |
| P3 | JSON fields that the spec does not name | Accepted, then dropped | The spec forbids refusing them. It does not ask to keep them. A later version can add them without breaking the API |
| P4 | PATCH requests | No partial types here. The messages library merges the received fields into the JSON of the stored object, then decodes the result with this library | One set of rules checks the final object. No second type for each class |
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
- headers, pagination, status codes, Versions and Credentials: the transport
  library;
- cost calculation from a Tariff, and any rule that needs two objects from
  different requests: the engine modules;
- the optional modules Payments and Bookings.

## Approaches

| | Approach | For | Against |
| --- | --- | --- | --- |
| A | Checked, immutable classes that also read and write JSON | The property names of the spec are the JSON names, so each name exists once. The official examples test this library directly. The transport library, the messages library and the engine share one encoding | Differs from OCPP, where the transport library holds the JSON code |
| B | The split of OCPP: classes here, generated JSON code in the transport library | Same shape as `ocpp21types` and `ocpp21j` | All 323 fields exist twice. The first library cannot run the official examples. Every user of the types needs the transport library |
| C | Plain structs with JSON tags and a `Validate` method | About half the code | A caller can forget `Validate`, so an invalid object can reach the engine. Differs from every OCPP library |

**Decision: A.** OCPP keeps JSON apart because its spec does: Part 2 defines
the types and Part 4 defines JSON. OCPI has no such split. Its Types chapter
states the JSON form of a class, an enum and a number.

A trial of the decoder confirmed three points: nested errors carry their
full path, all errors come back together, and an unknown field is ignored.

## Design

The names, constructors and errors follow `ocpp21types`, so the two families
read the same.

### Classes

```go
type EnergyContractFields struct {
    SupplierName String64  `json:"supplier_name"`
    ContractId   *String64 `json:"contract_id,omitempty"`
}

type EnergyContract struct{ fields EnergyContractFields }

func NewEnergyContract(fields EnergyContractFields) (EnergyContract, error)

func (e EnergyContract) SupplierName() String64
func (e EnergyContract) ContractId() *String64
func (e EnergyContract) String() string
func (e EnergyContract) MarshalJSON() ([]byte, error)
func (e *EnergyContract) UnmarshalJSON(data []byte) error
```

- The spec's cardinality sets the Go type: `1` is a value, `?` is a pointer,
  `*` and `+` are slices. An empty `+` list is refused.
- The JSON tag is the only place that names a property. A tag without
  `omitempty` marks a required field.
- An accessor returns a copy, so nothing changes a value after its
  constructor.
- `UnmarshalJSON` reads the fields, then calls the constructor. There is one
  set of rules for both ways in.
- `null` in an optional field means absent. In a required field it is refused.
- One unexported helper decodes every class. It matches property names
  exactly; `encoding/json` alone ignores case.

### Base types

| Spec type | Go type | Rule |
| --- | --- | --- |
| `string(n)` | `String2` to `String5000`, 16 lengths, and `String` | Printable UTF-8, at most n characters |
| `CiString(n)` | `CiString2` to `CiString255`, 10 lengths, and `CiString` | Printable ASCII, at most n characters. `Equal` ignores case |
| `DateTime` | `DateTime` | Only the forms that the spec lists: UTC, with or without `Z`, at most 25 characters. `+00:00` is refused. Written with `Z` |
| `number` | `Number` | An exact decimal, never a `float64`, because it holds money and energy |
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
| `Location` | `publish_allowed_to` only when `publish` is false; `id` unique in `parking_places` |
| `PublishTokenType` | At least one of `uid`, `visual_number` and `group_id`; `uid` needs `type`; `visual_number` needs `issuer` |
| `Hours` | `regular_hours` if, and only if, `twentyfourseven` is false |
| `RegularHours` | `weekday` 1 to 7; the time format; `period_end` later than `period_begin` |
| `GeoLocation`, `AdditionalGeoLocation` | The format of `latitude` and `longitude` |
| `EnergySource` | `percentage` 0 to 100 |
| `TariffRestrictions` | The format of times and dates |
| `TariffElement` | With `reservation`, only `FLAT` and `TIME` price components |
| `CDR` | A credit CDR needs `credit_reference_id`; any other CDR has an `id` of at most 36 characters; no dimension that the spec marks "Session Only" |
| `CdrDimension` | `STATE_OF_CHARGE` 0 to 100 |
| `ChargingProfile`, `ChargingProfilePeriod` | At most one decimal in `min_charging_rate` and `limit` |

### Errors

A constructor returns a `*ValidationError` for each broken rule, joined. It
names the path of the field, the rule in the words of the spec and the
section. It wraps `ErrEmptyValue` or `ErrInvalidValue`. The text gives the
length of a refused value, never the value: a Token `uid` identifies a driver.

## Known gaps

When the spec contradicts itself or is silent, the library enforces nothing
and records the gap in the godoc.

| Gap | What the library does |
| --- | --- |
| `cdr_example.json` has a Tariff without the required `tax_included` | Refuses it. A test records it as a known bad example |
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

- [ ] **1. Tooling.** Copy the shared files of the engine repositories:
  Makefile, CI, lint, release scripts and policies. Write the README and
  AGENTS.md for this library.
  Check: `make check` passes on an empty package.
- [ ] **2. Spec copies.** Add the chapters and the 61 examples to
  `testdata/spec`, with the tag, the commit and the copyright notice. Add a
  functional test that parses the tables and finds 55 classes, 323 fields, 36
  enums and 242 values.
- [ ] **3. Errors, enums and the decoder.** `ValidationError`, the two
  sentinel errors, `Parse` for enums, and the decode helper.
  Tests: path of a nested error, all errors reported, `null`, wrong case of a
  name, an unknown field, a value that is not an object. Fuzz the decoder.
- [ ] **4. Strings.** The `String` and `CiString` types.
  Tests: the limit counts characters, not bytes; control characters;
  non-ASCII in a `CiString`; `Equal`; `#NA` in a `CiString2`. Fuzz both.
- [ ] **5. DateTime, Number and URL.**
  Tests: the six forms of the spec; `+00:00` refused; `0.1` stays `0.1`;
  `1e3` is 1000; an exponent such as `1e999999999` is refused before it uses
  memory. Fuzz all three.
- [ ] **6. Types chapter.** `DisplayText`, `Price`, `TaxAmount`, `Role`.
- [ ] **7. Business details.** `BusinessDetails`, `Image`, `ImageCategory`,
  which the Credentials object needs.
- [ ] **8. Conformance test.** Compare the tables of task 2 with the Go types,
  through the JSON tags. It lists the classes still missing; the list only
  gets shorter, and task 18 removes it.

### Release v0.2.0: Locations, for M4

- [ ] **9. Enums of Locations**, 14 left, and `TokenType`.
- [ ] **10. Small classes:** positions, hours, energy mix, status schedule,
  `EVSEParking` and `PublishTokenType`.
- [ ] **11. `Connector`, `EVSE`, `Parking` and `Location`.** Run every Location
  example. Benchmark the decoding of one Location: it is the largest object
  that parties sync.

### Release v0.3.0: the other modules

- [ ] **12. Tokens**, with `ProfileType` from Sessions.
- [ ] **13. Tariffs.** Run all the Tariff examples.
- [ ] **14. Sessions**, with the classes it shares with CDRs: `CdrToken`,
  `ChargingPeriod`, `CdrDimension` and `AuthMethod`.
- [ ] **15. CDRs.** Benchmark the decoding of one CDR.
- [ ] **16. Commands.**
- [ ] **17. Charging Profiles, Hub Client Info and Invoice Reconciliation.**
- [ ] **18. Exit gate.** Remove the list of missing classes from the
  conformance test. Every example round-trips, apart from the known bad ones.

v1.0.0 follows when M4 has used the library with real Locations. The
maintainer signs each release tag.

## What else M2 needs

| What | Who |
| --- | --- |
| A repository for the 2.3.0 transport library. The spec plan names it `ocpi230http` | The maintainer creates it |
| The plan of that library. It can start when v0.1.0 is out | Next plan |
