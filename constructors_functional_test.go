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
		ocpi230types.NewBusinessDetails,
		ocpi230types.NewCiString,
		ocpi230types.NewCiString2,
		ocpi230types.NewCiString3,
		ocpi230types.NewCiString4,
		ocpi230types.NewCiString5,
		ocpi230types.NewDateTime,
		ocpi230types.NewDisplayText,
		ocpi230types.NewImage,
		ocpi230types.NewNumber,
		ocpi230types.NewPrice,
		ocpi230types.NewString,
		ocpi230types.NewString2,
		ocpi230types.NewString64,
		ocpi230types.NewString100,
		ocpi230types.NewString512,
		ocpi230types.NewTaxAmount,
		ocpi230types.NewURL,
		ocpi230types.ParseImageCategory,
		ocpi230types.ParseRole,
	} {
		value := reflect.ValueOf(constructor)
		byType[value.Type().Out(resultValue)] = value
	}

	return byType
}

// classes returns the class types by name: those whose constructor takes a
// struct of fields.
func (c constructors) classes() map[string]reflect.Type {
	classes := make(map[string]reflect.Type)

	for class, constructor := range c {
		if constructor.Type().In(onlyInput).Kind() == reflect.Struct {
			classes[class.Name()] = class
		}
	}

	return classes
}

// fields returns the struct of fields that the constructor of class takes.
func (c constructors) fields(class reflect.Type) reflect.Type {
	return c[class].Type().In(onlyInput)
}
