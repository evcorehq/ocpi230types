package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*AdditionalGeoLocation)(nil)

// AdditionalGeoLocationFields holds the fields of an [AdditionalGeoLocation].
// Create each value with its own constructor. A nil pointer leaves an optional
// field out.
type AdditionalGeoLocationFields struct {
	// Latitude is latitude, string(10), required: "Latitude of the point in
	// decimal degree. Example: 50.770774." It has 5 to 7 decimals after a
	// point.
	Latitude String10
	// Longitude is longitude, string(11), required: "Longitude of the point
	// in decimal degree. Example: -126.104965." It has 5 to 7 decimals after
	// a point.
	Longitude String11
	// Name is name, [DisplayText], optional: "Name of the point in local
	// language or as written at the location."
	Name *DisplayText
}

// AdditionalGeoLocation is the OCPI 2.3.0 class AdditionalGeoLocation: "This
// class defines an additional geo location that is relevant for the Charge
// Point."
//
// "The geodetic system to be used is WGS 84." The constructor checks the
// format, not the range of the degrees.
//
// Do not compare two AdditionalGeoLocation values with ==, because an optional
// field is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, AdditionalGeoLocation class.
type AdditionalGeoLocation struct {
	latitude  String10
	longitude String11
	name      *DisplayText
}

// NewAdditionalGeoLocation creates an [AdditionalGeoLocation].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Latitude or Longitude is empty.
//   - [ErrInvalidValue] if Latitude or Longitude has another format. "#NA" is
//     accepted, as in any string field.
func NewAdditionalGeoLocation(
	fields AdditionalGeoLocationFields,
) (AdditionalGeoLocation, error) {
	err := checkPosition(
		fields.Latitude, fields.Longitude, "Locations, AdditionalGeoLocation",
	)
	if err != nil {
		return AdditionalGeoLocation{}, err
	}

	return AdditionalGeoLocation{
		latitude:  fields.Latitude,
		longitude: fields.Longitude,
		name:      copyPointer(fields.Name),
	}, nil
}

// Latitude returns the field latitude.
func (a AdditionalGeoLocation) Latitude() String10 { return a.latitude }

// Longitude returns the field longitude.
func (a AdditionalGeoLocation) Longitude() String11 { return a.longitude }

// Name returns a copy of the field name, or nil if it is absent.
func (a AdditionalGeoLocation) Name() *DisplayText {
	return copyPointer(a.name)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (a AdditionalGeoLocation) String() string {
	text := newClassText("AdditionalGeoLocation")
	text.add("latitude", a.latitude)
	text.add("longitude", a.longitude)
	addOptional(text, "name", a.name)

	return text.String()
}
