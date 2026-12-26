package ocpi230types

import (
	"errors"
	"fmt"
	"regexp"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*GeoLocation)(nil)

// GeoLocationFields holds the fields of a [GeoLocation]. Create each value
// with its own constructor.
type GeoLocationFields struct {
	// Latitude is latitude, string(10), required: "Latitude of the point in
	// decimal degree. Example: 50.770774." It has 5 to 7 decimals after a
	// point.
	Latitude String10
	// Longitude is longitude, string(11), required: "Longitude of the point
	// in decimal degree. Example: -126.104965." It has 5 to 7 decimals after
	// a point.
	Longitude String11
}

// GeoLocation is the OCPI 2.3.0 class GeoLocation: "This class defines the geo
// location of the Charge Point."
//
// "The geodetic system to be used is WGS 84." The constructor checks the
// format, not the range of the degrees.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GeoLocation class.
type GeoLocation struct {
	latitude  String10
	longitude String11
}

// NewGeoLocation creates a [GeoLocation].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Latitude or Longitude is empty.
//   - [ErrInvalidValue] if Latitude or Longitude has another format. "#NA" is
//     accepted, as in any string field.
func NewGeoLocation(fields GeoLocationFields) (GeoLocation, error) {
	err := checkPosition(
		fields.Latitude, fields.Longitude, "Locations, GeoLocation",
	)
	if err != nil {
		return GeoLocation{}, err
	}

	return GeoLocation{
		latitude:  fields.Latitude,
		longitude: fields.Longitude,
	}, nil
}

var (
	// latitudeShape and longitudeShape are the regular expressions of the
	// spec. "#NA" stands for a position that cannot be filled.
	latitudeShape  = regexp.MustCompile(`^(-?[0-9]{1,2}\.[0-9]{5,7}|#NA)$`)
	longitudeShape = regexp.MustCompile(`^(-?[0-9]{1,3}\.[0-9]{5,7}|#NA)$`)
)

// checkPosition checks the format of the two fields of a position. The section
// names the class that holds them.
func checkPosition(
	latitude String10, longitude String11, section string,
) error {
	return errors.Join(
		checkShape("latitude", latitude.Value(), latitudeShape, textRule{
			typeName: "string(10)", section: section,
			rule: "the format must be -?[0-9]{1,2}\\.[0-9]{5,7}",
		}),
		checkShape("longitude", longitude.Value(), longitudeShape, textRule{
			typeName: "string(11)", section: section,
			rule: "the format must be -?[0-9]{1,3}\\.[0-9]{5,7}",
		}),
	)
}

// Latitude returns the field latitude.
func (g GeoLocation) Latitude() String10 { return g.latitude }

// Longitude returns the field longitude.
func (g GeoLocation) Longitude() String11 { return g.longitude }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (g GeoLocation) String() string {
	text := newClassText("GeoLocation")
	text.add("latitude", g.latitude)
	text.add("longitude", g.longitude)

	return text.String()
}
