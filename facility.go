package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Facility("")

// Facility is the OCPI 2.3.0 OpenEnum Facility: a facility at or near a
// location.
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Facility OpenEnum.
type Facility string

// The values of [Facility] that OCPI 2.3.0 Edition 2 lists in Locations,
// Facility OpenEnum.
const (
	// FacilityHotel is "HOTEL": "A hotel."
	FacilityHotel Facility = "HOTEL"
	// FacilityRestaurant is "RESTAURANT": "A restaurant."
	FacilityRestaurant Facility = "RESTAURANT"
	// FacilityCafe is "CAFE": "A cafe."
	FacilityCafe Facility = "CAFE"
	// FacilityMall is "MALL": "A mall or shopping center."
	FacilityMall Facility = "MALL"
	// FacilitySupermarket is "SUPERMARKET": "A supermarket."
	FacilitySupermarket Facility = "SUPERMARKET"
	// FacilitySport is "SPORT": "Sport facilities: gym, field etc."
	FacilitySport Facility = "SPORT"
	// FacilityRecreationArea is "RECREATION_AREA": "A recreation area."
	FacilityRecreationArea Facility = "RECREATION_AREA"
	// FacilityNature is "NATURE": "Located in, or close to, a park, nature
	// reserve etc."
	FacilityNature Facility = "NATURE"
	// FacilityMuseum is "MUSEUM": "A museum."
	FacilityMuseum Facility = "MUSEUM"
	// FacilityBikeSharing is "BIKE_SHARING": "A bike/e-bike/e-scooter sharing
	// location."
	FacilityBikeSharing Facility = "BIKE_SHARING"
	// FacilityBusStop is "BUS_STOP": "A bus stop."
	FacilityBusStop Facility = "BUS_STOP"
	// FacilityTaxiStand is "TAXI_STAND": "A taxi stand."
	FacilityTaxiStand Facility = "TAXI_STAND"
	// FacilityTramStop is "TRAM_STOP": "A tram stop/station."
	FacilityTramStop Facility = "TRAM_STOP"
	// FacilityMetroStation is "METRO_STATION": "A metro station."
	FacilityMetroStation Facility = "METRO_STATION"
	// FacilityTrainStation is "TRAIN_STATION": "A train station."
	FacilityTrainStation Facility = "TRAIN_STATION"
	// FacilityAirport is "AIRPORT": "An airport."
	FacilityAirport Facility = "AIRPORT"
	// FacilityParkingLot is "PARKING_LOT": "A parking lot."
	FacilityParkingLot Facility = "PARKING_LOT"
	// FacilityCarpoolParking is "CARPOOL_PARKING": "A carpool parking."
	FacilityCarpoolParking Facility = "CARPOOL_PARKING"
	// FacilityFuelStation is "FUEL_STATION": "A Fuel station."
	FacilityFuelStation Facility = "FUEL_STATION"
	// FacilityWiFi is "WIFI": "Wifi or other type of internet available."
	FacilityWiFi Facility = "WIFI"
)

// IsKnown reports whether the spec lists the value.
func (f Facility) IsKnown() bool {
	switch f {
	case FacilityHotel, FacilityRestaurant, FacilityCafe, FacilityMall,
		FacilitySupermarket, FacilitySport, FacilityRecreationArea,
		FacilityNature, FacilityMuseum, FacilityBikeSharing, FacilityBusStop,
		FacilityTaxiStand, FacilityTramStop, FacilityMetroStation,
		FacilityTrainStation, FacilityAirport, FacilityParkingLot,
		FacilityCarpoolParking, FacilityFuelStation, FacilityWiFi:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (f Facility) String() string { return string(f) }

// ParseFacility returns the [Facility] whose value is input. It accepts a
// value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseFacility(input string) (Facility, error) {
	return parseOpenEnum[Facility](
		input, "Facility", "Locations, Facility",
	)
}
