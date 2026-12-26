//go:build !unit && !integration

package ocpi230types_test

import (
	"reflect"
	"slices"

	"github.com/evcorehq/ocpi230types"
)

// The results of a constructor.
const (
	resultValue = iota
	resultError
)

// onlyInput is the index of the one parameter of a constructor.
const onlyInput = 0

// constructors holds the constructor of each type, by the type that it
// returns.
type constructors map[reflect.Type]reflect.Value

// allConstructors returns every constructor of the package.
func allConstructors() constructors {
	byType := make(constructors)

	for _, constructor := range slices.Concat(
		typeConstructors(), enumConstructors(), classConstructors(),
	) {
		value := reflect.ValueOf(constructor)
		byType[value.Type().Out(resultValue)] = value
	}

	return byType
}

// typeConstructors returns the constructors of the types that hold one value.
// Add each new type to one of these three lists.
func typeConstructors() []any {
	return []any{
		ocpi230types.NewCiString,
		ocpi230types.NewCiString2,
		ocpi230types.NewCiString3,
		ocpi230types.NewCiString4,
		ocpi230types.NewCiString5,
		ocpi230types.NewCiString25,
		ocpi230types.NewCiString32,
		ocpi230types.NewCiString36,
		ocpi230types.NewCiString39,
		ocpi230types.NewCiString48,
		ocpi230types.NewCiString255,
		ocpi230types.NewDateTime,
		ocpi230types.NewNumber,
		ocpi230types.NewString,
		ocpi230types.NewString2,
		ocpi230types.NewString3,
		ocpi230types.NewString4,
		ocpi230types.NewString5,
		ocpi230types.NewString10,
		ocpi230types.NewString11,
		ocpi230types.NewString12,
		ocpi230types.NewString16,
		ocpi230types.NewString20,
		ocpi230types.NewString45,
		ocpi230types.NewString50,
		ocpi230types.NewString64,
		ocpi230types.NewString100,
		ocpi230types.NewString255,
		ocpi230types.NewString512,
		ocpi230types.NewString5000,
		ocpi230types.NewURL,
	}
}

// enumConstructors returns the constructors of the enums.
func enumConstructors() []any {
	return []any{
		ocpi230types.ParseAllowedType,
		ocpi230types.ParseAuthMethod,
		ocpi230types.ParseCapability,
		ocpi230types.ParseCdrDimensionType,
		ocpi230types.ParseChargingPreferencesResponse,
		ocpi230types.ParseChargingProfileResponseType,
		ocpi230types.ParseChargingProfileResultType,
		ocpi230types.ParseChargingRateUnit,
		ocpi230types.ParseCommandResponseType,
		ocpi230types.ParseCommandResultType,
		ocpi230types.ParseCommandType,
		ocpi230types.ParseConnectionStatus,
		ocpi230types.ParseConnectorCapability,
		ocpi230types.ParseConnectorFormat,
		ocpi230types.ParseConnectorType,
		ocpi230types.ParseDayOfWeek,
		ocpi230types.ParseEVSEPosition,
		ocpi230types.ParseEnergySourceCategory,
		ocpi230types.ParseEnvironmentalImpactCategory,
		ocpi230types.ParseFacility,
		ocpi230types.ParseImageCategory,
		ocpi230types.ParseParkingDirection,
		ocpi230types.ParseParkingRestriction,
		ocpi230types.ParseParkingType,
		ocpi230types.ParsePowerType,
		ocpi230types.ParseProfileType,
		ocpi230types.ParseReservationRestrictionType,
		ocpi230types.ParseRole,
		ocpi230types.ParseSessionStatus,
		ocpi230types.ParseStatus,
		ocpi230types.ParseTariffDimensionType,
		ocpi230types.ParseTariffType,
		ocpi230types.ParseTaxIncluded,
		ocpi230types.ParseTokenType,
		ocpi230types.ParseVehicleType,
		ocpi230types.ParseWhitelistType,
	}
}

// classConstructors returns the constructors of the classes.
func classConstructors() []any {
	return []any{
		ocpi230types.NewActiveChargingProfile,
		ocpi230types.NewActiveChargingProfileResult,
		ocpi230types.NewAdditionalGeoLocation,
		ocpi230types.NewAuthorizationInfo,
		ocpi230types.NewBusinessDetails,
		ocpi230types.NewCDR,
		ocpi230types.NewCancelReservation,
		ocpi230types.NewCdrDimension,
		ocpi230types.NewCdrLocation,
		ocpi230types.NewCdrToken,
		ocpi230types.NewChargingPeriod,
		ocpi230types.NewChargingPreferences,
		ocpi230types.NewChargingProfile,
		ocpi230types.NewChargingProfilePeriod,
		ocpi230types.NewChargingProfileResponse,
		ocpi230types.NewChargingProfileResult,
		ocpi230types.NewClearProfileResult,
		ocpi230types.NewClientInfo,
		ocpi230types.NewCommandResponse,
		ocpi230types.NewCommandResult,
		ocpi230types.NewConnector,
		ocpi230types.NewDisplayText,
		ocpi230types.NewEVSE,
		ocpi230types.NewEVSEParking,
		ocpi230types.NewEnergyContract,
		ocpi230types.NewEnergyMix,
		ocpi230types.NewEnergySource,
		ocpi230types.NewEnvironmentalImpact,
		ocpi230types.NewExceptionalPeriod,
		ocpi230types.NewGeoLocation,
		ocpi230types.NewHours,
		ocpi230types.NewImage,
		ocpi230types.NewInvoiceReconciliationRecord,
		ocpi230types.NewLocation,
		ocpi230types.NewLocationReferences,
		ocpi230types.NewParking,
		ocpi230types.NewPrice,
		ocpi230types.NewPriceComponent,
		ocpi230types.NewPriceLimit,
		ocpi230types.NewPublishTokenType,
		ocpi230types.NewRegularHours,
		ocpi230types.NewReserveNow,
		ocpi230types.NewSession,
		ocpi230types.NewSetChargingProfile,
		ocpi230types.NewSignedData,
		ocpi230types.NewSignedValue,
		ocpi230types.NewStartSession,
		ocpi230types.NewStatusSchedule,
		ocpi230types.NewStopSession,
		ocpi230types.NewTariff,
		ocpi230types.NewTariffElement,
		ocpi230types.NewTariffRestrictions,
		ocpi230types.NewTaxAmount,
		ocpi230types.NewToken,
		ocpi230types.NewUnlockConnector,
	}
}

// classes returns the class types by name: those whose constructor takes a
// struct of fields.
func (c constructors) classes() map[string]reflect.Type {
	return c.named(func(constructor reflect.Type) bool {
		return constructor.In(onlyInput).Kind() == reflect.Struct
	})
}

// enums returns the enum types by name: the string types.
func (c constructors) enums() map[string]reflect.Type {
	return c.named(func(constructor reflect.Type) bool {
		return constructor.Out(resultValue).Kind() == reflect.String
	})
}

// named returns by name the types whose constructor matches.
func (c constructors) named(
	matches func(constructor reflect.Type) bool,
) map[string]reflect.Type {
	types := make(map[string]reflect.Type)

	for typ, constructor := range c {
		if matches(constructor.Type()) {
			types[typ.Name()] = typ
		}
	}

	return types
}

// fields returns the struct of fields that the constructor of class takes.
func (c constructors) fields(class reflect.Type) reflect.Type {
	return c[class].Type().In(onlyInput)
}
