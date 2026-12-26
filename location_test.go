//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// locationFields returns the required fields of a Location.
func locationFields(t *testing.T) ocpi230types.LocationFields {
	t.Helper()

	coordinates := create(t, ocpi230types.NewGeoLocation,
		ocpi230types.GeoLocationFields{
			Latitude:  create(t, ocpi230types.NewString10, "51.047599"),
			Longitude: create(t, ocpi230types.NewString11, "3.729944"),
		})
	timeZone := create(t, ocpi230types.NewString255, "Europe/Brussels")

	var fields ocpi230types.LocationFields

	fields.CountryCode = create(t, ocpi230types.NewCiString2, "BE")
	fields.PartyId = create(t, ocpi230types.NewCiString3, "BEC")
	fields.Id = create(t, ocpi230types.NewCiString36, "LOC1")
	fields.Publish = true
	fields.Address = create(t, ocpi230types.NewString255, "Laan 3A")
	fields.City = create(t, ocpi230types.NewString45, "Gent")
	fields.Country = create(t, ocpi230types.NewString3, "BEL")
	fields.Coordinates = coordinates
	fields.TimeZone = timeZone
	fields.LastUpdated = create(t, ocpi230types.NewDateTime, updated)

	return fields
}

func TestLocation(t *testing.T) {
	t.Parallel()

	fields := locationFields(t)
	fields.ChargingWhenClosed = new(false)
	fields.Evses = []ocpi230types.EVSE{
		create(t, ocpi230types.NewEVSE, evseFields(t, evseUid)),
	}
	location := create(t, ocpi230types.NewLocation, fields)

	clear(fields.Evses)

	if got := location.Evses()[first].Uid().Value(); got != evseUid {
		t.Errorf(mismatch, got, evseUid)
	}

	checkString(t, location, "Location{country_code: BE, party_id: BEC, "+
		"id: LOC1, publish: true, address: Laan 3A, city: Gent, "+
		"country: BEL, coordinates: GeoLocation{latitude: 51.047599, "+
		"longitude: 3.729944}, evses: [1 items], "+
		"time_zone: Europe/Brussels, charging_when_closed: false, "+
		"last_updated: "+updated+"}")
}

func TestNewLocation_ChecksTheFields(t *testing.T) {
	t.Parallel()

	group := create(t, ocpi230types.NewCiString36, "G1")

	var token ocpi230types.PublishTokenTypeFields

	token.GroupId = &group

	fields := locationFields(t)
	fields.PublishAllowedTo = []ocpi230types.PublishTokenType{
		create(t, ocpi230types.NewPublishTokenType, token),
	}
	fields.ParkingType = new(ocpi230types.ParkingType("\n"))
	fields.Facilities = []ocpi230types.Facility{"\n"}

	_, err := ocpi230types.NewLocation(fields)
	checkErrors(t, err,
		"publish_allowed_to", "parking_type", "facilities[0]")

	fields.Publish, fields.ParkingType, fields.Facilities = false, nil, nil
	create(t, ocpi230types.NewLocation, fields)
}

func TestNewLocation_NeedsUniqueIdentifiers(t *testing.T) {
	t.Parallel()

	fields := locationFields(t)

	for _, identifier := range []string{"a", "A"} {
		fields.Evses = append(fields.Evses, create(
			t, ocpi230types.NewEVSE, evseFields(t, identifier),
		))
		fields.ParkingPlaces = append(fields.ParkingPlaces, create(
			t, ocpi230types.NewParking, parkingFields(t, identifier),
		))
	}

	_, err := ocpi230types.NewLocation(fields)
	checkErrors(t, err, "evses[1].uid", "parking_places[1].id")
}
