//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// position returns the fields of a position.
func position(
	t *testing.T, latitude, longitude string,
) ocpi230types.GeoLocationFields {
	t.Helper()

	return ocpi230types.GeoLocationFields{
		Latitude:  create(t, ocpi230types.NewString10, latitude),
		Longitude: create(t, ocpi230types.NewString11, longitude),
	}
}

func TestGeoLocation(t *testing.T) {
	t.Parallel()

	fields := position(t, "50.770774", "-126.104965")
	location := create(t, ocpi230types.NewGeoLocation, fields)

	if location.Latitude() != fields.Latitude ||
		location.Longitude() != fields.Longitude {
		t.Errorf(mismatch, location, fields)
	}

	checkString(t, location,
		"GeoLocation{latitude: 50.770774, longitude: -126.104965}")

	create(t, ocpi230types.NewGeoLocation, position(t, noData, noData))
}

func TestNewGeoLocation_ChecksTheFormat(t *testing.T) {
	t.Parallel()

	const latitude, longitude, valid = "latitude", "longitude", "50.77077"

	for _, test := range []struct {
		latitude, longitude string
		want                []string
	}{
		{"", "", []string{latitude + empty, longitude + empty}},
		{"50.7707", "126.1049", []string{latitude, longitude}},
		{"150.77077", "4.10496", []string{latitude}},
		{"+50.77077", "4.10496", []string{latitude}},
		{valid, "4,10496", []string{longitude}},
		{valid, "1004.10496", []string{longitude}},
	} {
		_, err := ocpi230types.NewGeoLocation(
			position(t, test.latitude, test.longitude),
		)
		checkErrors(t, err, test.want...)
	}
}

func TestAdditionalGeoLocation(t *testing.T) {
	t.Parallel()

	name := create(t, ocpi230types.NewDisplayText,
		ocpi230types.DisplayTextFields{
			Language: create(t, ocpi230types.NewString2, "en"),
			Text:     create(t, ocpi230types.NewString512, "Entrance"),
		})
	point := position(t, "50.77077", "4.10497")
	fields := ocpi230types.AdditionalGeoLocationFields{
		Latitude:  point.Latitude,
		Longitude: point.Longitude,
		Name:      &name,
	}
	location := create(t, ocpi230types.NewAdditionalGeoLocation, fields)

	if location.Latitude() != fields.Latitude ||
		location.Longitude() != fields.Longitude || *location.Name() != name {
		t.Errorf(mismatch, location, fields)
	}

	checkString(t, location, "AdditionalGeoLocation{latitude: 50.77077, "+
		"longitude: 4.10497, name: DisplayText{language: en, text: Entrance}}")

	fields.Latitude = create(t, ocpi230types.NewString10, "")
	_, err := ocpi230types.NewAdditionalGeoLocation(fields)
	checkErrors(t, err, "latitude"+empty)
}

func TestEVSEParking(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.EVSEParkingFields{
		ParkingId:    create(t, ocpi230types.NewCiString36, "P1"),
		EvsePosition: nil,
	}
	parking := create(t, ocpi230types.NewEVSEParking, fields)
	checkString(t, parking, "EVSEParking{parking_id: P1}")

	fields.EvsePosition = new(ocpi230types.EVSEPositionLeft)
	parking = create(t, ocpi230types.NewEVSEParking, fields)

	if parking.ParkingId() != fields.ParkingId ||
		*parking.EvsePosition() != ocpi230types.EVSEPositionLeft {
		t.Errorf(mismatch, parking, fields)
	}

	checkString(t, parking,
		"EVSEParking{parking_id: P1, evse_position: LEFT}")

	*fields.EvsePosition = "BEHIND"
	_, err := ocpi230types.NewEVSEParking(fields)
	checkErrors(t, err, "evse_position")
}
