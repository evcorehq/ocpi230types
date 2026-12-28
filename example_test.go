//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi230types"
)

// Example builds an object from its values. Each constructor checks the rules
// of the spec, so a value that comes without an error is valid. The error of a
// refused value names the rule, and never the value.
func Example() {
	latitude, latitudeErr := ocpi230types.NewString10("50.770774")
	longitude, longitudeErr := ocpi230types.NewString11("-126.104965")

	position, err := ocpi230types.NewGeoLocation(ocpi230types.GeoLocationFields{
		Latitude: latitude, Longitude: longitude,
	})
	fmt.Println(errors.Join(latitudeErr, longitudeErr, err))
	fmt.Println(position.Latitude(), position.Longitude())

	_, err = ocpi230types.NewCiString3("TNMX")
	fmt.Println(errors.Is(err, ocpi230types.ErrInvalidValue))
	fmt.Println(err)

	for _, broken := range ocpi230types.ValidationErrors(err) {
		fmt.Println("section:", broken.Section)
	}
	// Output:
	// <nil>
	// 50.770774 -126.104965
	// true
	// invalid value (4 bytes): at most 3 characters are allowed (CiString(3); OCPI 2.3.0, Types, CiString)
	// section: Types, CiString
}
