//go:build !unit && !integration

package ocpi230types_test

import (
	"reflect"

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

// allConstructors returns every constructor of the package. Add each new
// type here.
func allConstructors() constructors {
	byType := make(constructors)

	for _, constructor := range []any{
		ocpi230types.NewAdditionalGeoLocation,
		ocpi230types.NewBusinessDetails,
		ocpi230types.NewCiString2,
		ocpi230types.NewCiString3,
		ocpi230types.NewCiString4,
		ocpi230types.NewCiString5,
		ocpi230types.NewCiString36,
		ocpi230types.NewCiString,
		ocpi230types.NewDateTime,
		ocpi230types.NewDisplayText,
		ocpi230types.NewEVSEParking,
		ocpi230types.NewEnergyMix,
		ocpi230types.NewEnergySource,
		ocpi230types.NewEnvironmentalImpact,
		ocpi230types.NewExceptionalPeriod,
		ocpi230types.NewGeoLocation,
		ocpi230types.NewHours,
		ocpi230types.NewImage,
		ocpi230types.NewNumber,
		ocpi230types.NewPrice,
		ocpi230types.NewPublishTokenType,
		ocpi230types.NewRegularHours,
		ocpi230types.NewStatusSchedule,
		ocpi230types.NewString2,
		ocpi230types.NewString5,
		ocpi230types.NewString10,
		ocpi230types.NewString11,
		ocpi230types.NewString64,
		ocpi230types.NewString100,
		ocpi230types.NewString512,
		ocpi230types.NewString,
		ocpi230types.NewTaxAmount,
		ocpi230types.NewURL,
		ocpi230types.ParseCapability,
		ocpi230types.ParseConnectorCapability,
		ocpi230types.ParseConnectorFormat,
		ocpi230types.ParseConnectorType,
		ocpi230types.ParseEVSEPosition,
		ocpi230types.ParseEnergySourceCategory,
		ocpi230types.ParseEnvironmentalImpactCategory,
		ocpi230types.ParseFacility,
		ocpi230types.ParseImageCategory,
		ocpi230types.ParseParkingDirection,
		ocpi230types.ParseParkingRestriction,
		ocpi230types.ParseParkingType,
		ocpi230types.ParsePowerType,
		ocpi230types.ParseRole,
		ocpi230types.ParseStatus,
		ocpi230types.ParseTokenType,
		ocpi230types.ParseVehicleType,
	} {
		value := reflect.ValueOf(constructor)
		byType[value.Type().Out(resultValue)] = value
	}

	return byType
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
