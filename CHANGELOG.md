# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- Add the enums `AllowedType`, `ProfileType` and `WhitelistType`.
- Add the classes `EnergyContract` and `LocationReferences`.
- Add the classes `AuthorizationInfo` and `Token`.
- Add the enums `DayOfWeek`, `ReservationRestrictionType`,
  `TariffDimensionType`, `TariffType` and `TaxIncluded`.
- Add the class `TariffRestrictions`.
- Add the classes `PriceComponent` and `TariffElement`.
- Add the classes `PriceLimit` and `Tariff`.
- Add the enums `AuthMethod`, `CdrDimensionType`, `ChargingPreferencesResponse`
  and `SessionStatus`.
- Add the classes `CdrDimension`, `CdrToken` and `ChargingPeriod`.
- Add the classes `ChargingPreferences` and `Session`.
- Add the types `String5000` and `CiString32`.
- Add the classes `SignedData` and `SignedValue`.
- Add the types `String20` and `CiString39`, and the class `CdrLocation`.
- Add the class `CDR`.
- Add the enums `CommandResponseType`, `CommandResultType` and `CommandType`.
- Add the classes `CommandResponse` and `CommandResult`.
- Add the classes `ReserveNow` and `StartSession`.
- Add the classes `CancelReservation`, `StopSession` and `UnlockConnector`.
- Add the enum `ChargingRateUnit` and the classes `ChargingProfile` and
  `ChargingProfilePeriod`.
- Add the enums `ChargingProfileResponseType` and `ChargingProfileResultType`.
- Add the classes `ChargingProfileResponse`, `ChargingProfileResult` and
  `ClearProfileResult`.
- Add the classes `ActiveChargingProfile`, `ActiveChargingProfileResult` and
  `SetChargingProfile`.
- Add the enum `ConnectionStatus`, and the classes `ClientInfo` and
  `InvoiceReconciliationRecord`.
- Add the type `CiString255`.

## [v0.2.0] - 2026-12-26

The Locations module: `Location`, `EVSE`, `Connector`, `Parking` and
everything that they use.

### Features

- Add the classes `Connector`, `EVSE`, `Location` and `Parking`.
- Add the classes `AdditionalGeoLocation`, `EVSEParking`, `EnergyMix`,
  `EnergySource`, `EnvironmentalImpact`, `ExceptionalPeriod`, `GeoLocation`,
  `Hours`, `PublishTokenType`, `RegularHours` and `StatusSchedule`.
- Add the enums `Capability`, `ConnectorCapability`, `ConnectorFormat`,
  `ConnectorType`, `EVSEPosition`, `EnergySourceCategory`,
  `EnvironmentalImpactCategory`, `Facility`, `ParkingDirection`,
  `ParkingRestriction`, `ParkingType`, `PowerType`, `Status`, `TokenType` and
  `VehicleType`.
- Add the types `String3`, `String4`, `String5`, `String10`, `String11`,
  `String12`, `String16`, `String45`, `String50` and `String255`.
- Add the types `CiString25`, `CiString36` and `CiString48`.

## [v0.1.0] - 2026-12-26

The first release: the Types chapter, and the classes that the Credentials
object needs.

### Features

- Add `ValidationError`, `ValidationErrors`, `ErrEmptyValue` and
  `ErrInvalidValue`.
- Add the `Role` enum.
- Add the types `String`, `String2`, `String64`, `String100` and `String512`.
- Add the types `CiString`, `CiString2`, `CiString3`, `CiString4` and
  `CiString5`.
- Add the types `DateTime`, `Number` and `URL`.
- Add the classes `DisplayText`, `Price` and `TaxAmount`.
- Add the `ImageCategory` enum and the classes `BusinessDetails` and `Image`.

### Documentation

- Add the [plan](docs/plans/types-library.md) of the library.

### Build System

- Add the shared tooling of the EVCore Go repositories: CI, Makefile,
  release scripts, docs layout, AGENTS.md and the license files.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): four test
  levels, set by file name and build constraint, and a coverage floor per
  package. CI checks both.
- Add unchanged copies of the spec chapters and examples in `testdata/spec`,
  and a test that reads every class and enum from them.

[Unreleased]: https://github.com/evcorehq/ocpi230types/compare/v0.2.0...HEAD
[v0.2.0]: https://github.com/evcorehq/ocpi230types/releases/tag/v0.2.0
[v0.1.0]: https://github.com/evcorehq/ocpi230types/releases/tag/v0.1.0
