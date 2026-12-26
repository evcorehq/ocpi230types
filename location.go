package ocpi230types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Location)(nil)

// LocationFields holds the fields of a [Location]. Create each value with its
// own constructor. A nil pointer leaves an optional field out.
type LocationFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the CPO that 'owns' this Location."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the CPO that 'owns'
	// this Location (following the ISO-15118 standard)."
	PartyId CiString3
	// Id is id, CiString(36), required: "Uniquely identifies the location
	// within the CPOs platform (and suboperator platforms). This field can
	// never be changed, modified or renamed."
	Id CiString36
	// Publish is publish, boolean, required: "Defines if a Location may be
	// published on an website or app etc. When this is set to false, only
	// tokens identified in the field: publish_allowed_to are allowed to be
	// shown this Location."
	Publish bool
	// PublishAllowedTo is publish_allowed_to, items of type
	// [PublishTokenType], a list that can be empty: "This field may only be
	// used when the publish field is set to false. Only owners of Tokens that
	// match all the set fields of one PublishToken in the list are allowed to
	// be shown this location."
	PublishAllowedTo []PublishTokenType
	// Name is name, string(255), optional: "Display name of the location."
	Name *String255
	// Address is address, string(255), required: "Street/block name and house
	// number if available."
	Address String255
	// City is city, string(45), required: "City or town."
	City String45
	// PostalCode is postal_code, string(10), optional: "Postal code of the
	// location, may only be omitted when the location has no postal code: in
	// some countries charging locations at highways don't have postal codes."
	PostalCode *String10
	// State is state, string(45), optional: "State or province of the
	// location, only to be used when relevant."
	State *String45
	// Country is country, string(3), required: "ISO 3166-1 alpha-3 code for
	// the country of this location." The constructor does not check that the
	// code exists.
	Country String3
	// Coordinates is coordinates, [GeoLocation], required: "Coordinates of
	// the location."
	Coordinates GeoLocation
	// RelatedLocations is related_locations, items of type
	// [AdditionalGeoLocation], a list that can be empty: "Geographical
	// location of related points relevant to the user."
	RelatedLocations []AdditionalGeoLocation
	// ParkingType is parking_type, [ParkingType], optional: "The general type
	// of parking at the charge point location."
	ParkingType *ParkingType
	// Evses is evses, items of type [EVSE], a list that can be empty: "List
	// of EVSEs that belong to this Location."
	Evses []EVSE
	// ParkingPlaces is parking_places, items of type [Parking], a list that
	// can be empty: "List of parking places that can be used by vehicles
	// charging at this Location."
	ParkingPlaces []Parking
	// Directions is directions, items of type [DisplayText], a list that can
	// be empty: "Human-readable directions on how to reach the location."
	Directions []DisplayText
	// Operator is operator, [BusinessDetails], optional: "Information of the
	// operator. When not specified, the information retrieved from the
	// Credentials module, selected by the country_code and party_id of this
	// Location, should be used instead."
	Operator *BusinessDetails
	// Suboperator is suboperator, [BusinessDetails], optional: "Information
	// of the suboperator if available."
	Suboperator *BusinessDetails
	// Owner is owner, [BusinessDetails], optional: "Information of the owner
	// if available."
	Owner *BusinessDetails
	// Facilities is facilities, items of type [Facility], a list that can be
	// empty: "Optional list of facilities this charging location directly
	// belongs to."
	Facilities []Facility
	// TimeZone is time_zone, string(255), required: "One of IANA tzdata's
	// TZ-values representing the time zone of the location. Examples:
	// "Europe/Oslo", "Europe/Zurich"." The constructor does not check that
	// the name exists.
	TimeZone String255
	// OpeningTimes is opening_times, [Hours], optional: "The times when the
	// EVSEs at the location can be accessed for charging."
	OpeningTimes *Hours
	// ChargingWhenClosed is charging_when_closed, boolean, optional:
	// "Indicates if the EVSEs are still charging outside the opening hours of
	// the location. E.g. when the parking garage closes its barriers over
	// night, is it allowed to charge till the next morning? Default: true".
	// An absent field stays nil: the constructor does not fill in the
	// default.
	ChargingWhenClosed *bool
	// Images is images, items of type [Image], a list that can be empty:
	// "Links to images related to the location such as photos or logos."
	Images []Image
	// EnergyMix is energy_mix, [EnergyMix], optional: "Details on the energy
	// supplied at this location."
	EnergyMix *EnergyMix
	// HelpPhone is help_phone, CiString(25), optional: "A telephone number
	// that a Driver using the Location may call for assistance. Calling this
	// number will typically connect the caller to the CPO's customer service
	// department."
	HelpPhone *CiString25
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// Location or one of its EVSEs or Connectors were last updated (or
	// created)."
	LastUpdated DateTime
}

// Location is the OCPI 2.3.0 class Location: "The Location object describes
// the location and its properties where a group of EVSEs that belong together
// are installed."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Location class.
type Location struct {
	countryCode        CiString2
	partyId            CiString3
	id                 CiString36
	publish            bool
	publishAllowedTo   []PublishTokenType
	name               *String255
	address            String255
	city               String45
	postalCode         *String10
	state              *String45
	country            String3
	coordinates        GeoLocation
	relatedLocations   []AdditionalGeoLocation
	parkingType        *ParkingType
	evses              []EVSE
	parkingPlaces      []Parking
	directions         []DisplayText
	operator           *BusinessDetails
	suboperator        *BusinessDetails
	owner              *BusinessDetails
	facilities         []Facility
	timeZone           String255
	openingTimes       *Hours
	chargingWhenClosed *bool
	images             []Image
	energyMix          *EnergyMix
	helpPhone          *CiString25
	lastUpdated        DateTime
}

// NewLocation creates a [Location].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Publish is true and PublishAllowedTo has items.
//   - ErrInvalidValue if ParkingType is not text that [ParseParkingType]
//     accepts, or an item of Facilities is not text that [ParseFacility]
//     accepts.
//   - ErrInvalidValue if two items of Evses have the same uid, or two items of
//     ParkingPlaces have the same id. The comparison ignores case.
func NewLocation(fields LocationFields) (Location, error) {
	err := errors.Join(
		checkPublishAllowedTo(&fields),
		checkOptionalEnum("parking_type", fields.ParkingType, ParseParkingType),
		checkUnique("evses", "uid", fields.Evses, EVSE.Uid, textRule{
			typeName: identifierType, section: "Locations, EVSE",
			rule: "Uniquely identifies the EVSE within the CPOs platform",
		}),
		checkUnique(
			"parking_places", "id", fields.ParkingPlaces, Parking.Id, textRule{
				typeName: identifierType, section: "Locations, Parking",
				rule: "The value of this field MUST be unique among all " +
					"Parking objects in the same Location object",
			},
		),
		checkEnums("facilities", fields.Facilities, ParseFacility),
	)
	if err != nil {
		return Location{}, err
	}

	return Location{
		countryCode:        fields.CountryCode,
		partyId:            fields.PartyId,
		id:                 fields.Id,
		publish:            fields.Publish,
		publishAllowedTo:   copyList(fields.PublishAllowedTo),
		name:               copyPointer(fields.Name),
		address:            fields.Address,
		city:               fields.City,
		postalCode:         copyPointer(fields.PostalCode),
		state:              copyPointer(fields.State),
		country:            fields.Country,
		coordinates:        fields.Coordinates,
		relatedLocations:   copyList(fields.RelatedLocations),
		parkingType:        copyPointer(fields.ParkingType),
		evses:              copyList(fields.Evses),
		parkingPlaces:      copyList(fields.ParkingPlaces),
		directions:         copyList(fields.Directions),
		operator:           copyPointer(fields.Operator),
		suboperator:        copyPointer(fields.Suboperator),
		owner:              copyPointer(fields.Owner),
		facilities:         copyList(fields.Facilities),
		timeZone:           fields.TimeZone,
		openingTimes:       copyPointer(fields.OpeningTimes),
		chargingWhenClosed: copyPointer(fields.ChargingWhenClosed),
		images:             copyList(fields.Images),
		energyMix:          copyPointer(fields.EnergyMix),
		helpPhone:          copyPointer(fields.HelpPhone),
		lastUpdated:        fields.LastUpdated,
	}, nil
}

// locationSection is the section that defines [Location].
const locationSection = "Locations, Location"

// checkPublishAllowedTo returns an error if a published Location also names
// the tokens that may see it.
func checkPublishAllowedTo(fields *LocationFields) error {
	count := len(fields.PublishAllowedTo)
	if !fields.Publish || count == noItems {
		return nil
	}

	return inField("publish_allowed_to", refused(
		"PublishTokenType", strconv.Itoa(count)+" items",
		"This field may only be used when the publish field is set to false",
		locationSection,
	))
}

// CountryCode returns the field country_code.
func (l Location) CountryCode() CiString2 { return l.countryCode }

// PartyId returns the field party_id.
func (l Location) PartyId() CiString3 { return l.partyId }

// Id returns the field id.
func (l Location) Id() CiString36 { return l.id }

// Publish returns the field publish.
func (l Location) Publish() bool { return l.publish }

// PublishAllowedTo returns a copy of the field publish_allowed_to, or nil if
// the list is empty.
func (l Location) PublishAllowedTo() []PublishTokenType {
	return copyList(l.publishAllowedTo)
}

// Name returns a copy of the field name, or nil if it is absent.
func (l Location) Name() *String255 { return copyPointer(l.name) }

// Address returns the field address.
func (l Location) Address() String255 { return l.address }

// City returns the field city.
func (l Location) City() String45 { return l.city }

// PostalCode returns a copy of the field postal_code, or nil if it is absent.
func (l Location) PostalCode() *String10 { return copyPointer(l.postalCode) }

// State returns a copy of the field state, or nil if it is absent.
func (l Location) State() *String45 { return copyPointer(l.state) }

// Country returns the field country.
func (l Location) Country() String3 { return l.country }

// Coordinates returns the field coordinates.
func (l Location) Coordinates() GeoLocation { return l.coordinates }

// RelatedLocations returns a copy of the field related_locations, or nil if
// the list is empty.
func (l Location) RelatedLocations() []AdditionalGeoLocation {
	return copyList(l.relatedLocations)
}

// ParkingType returns a copy of the field parking_type, or nil if it is
// absent.
func (l Location) ParkingType() *ParkingType {
	return copyPointer(l.parkingType)
}

// Evses returns a copy of the field evses, or nil if the list is empty.
func (l Location) Evses() []EVSE { return copyList(l.evses) }

// ParkingPlaces returns a copy of the field parking_places, or nil if the list
// is empty.
func (l Location) ParkingPlaces() []Parking { return copyList(l.parkingPlaces) }

// Directions returns a copy of the field directions, or nil if the list is
// empty.
func (l Location) Directions() []DisplayText { return copyList(l.directions) }

// Operator returns a copy of the field operator, or nil if it is absent.
func (l Location) Operator() *BusinessDetails { return copyPointer(l.operator) }

// Suboperator returns a copy of the field suboperator, or nil if it is absent.
func (l Location) Suboperator() *BusinessDetails {
	return copyPointer(l.suboperator)
}

// Owner returns a copy of the field owner, or nil if it is absent.
func (l Location) Owner() *BusinessDetails { return copyPointer(l.owner) }

// Facilities returns a copy of the field facilities, or nil if the list is
// empty.
func (l Location) Facilities() []Facility { return copyList(l.facilities) }

// TimeZone returns the field time_zone.
func (l Location) TimeZone() String255 { return l.timeZone }

// OpeningTimes returns a copy of the field opening_times, or nil if it is
// absent.
func (l Location) OpeningTimes() *Hours { return copyPointer(l.openingTimes) }

// ChargingWhenClosed returns a copy of the field charging_when_closed, or nil
// if it is absent.
func (l Location) ChargingWhenClosed() *bool {
	return copyPointer(l.chargingWhenClosed)
}

// Images returns a copy of the field images, or nil if the list is empty.
func (l Location) Images() []Image { return copyList(l.images) }

// EnergyMix returns a copy of the field energy_mix, or nil if it is absent.
func (l Location) EnergyMix() *EnergyMix { return copyPointer(l.energyMix) }

// HelpPhone returns a copy of the field help_phone, or nil if it is absent.
func (l Location) HelpPhone() *CiString25 { return copyPointer(l.helpPhone) }

// LastUpdated returns the field last_updated.
func (l Location) LastUpdated() DateTime { return l.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (l Location) String() string {
	text := newClassText("Location")
	text.add("country_code", l.countryCode)
	text.add("party_id", l.partyId)
	text.add("id", l.id)
	text.addBool("publish", l.publish)
	text.addList("publish_allowed_to", len(l.publishAllowedTo))
	addOptional(text, "name", l.name)
	text.add("address", l.address)
	text.add("city", l.city)
	addOptional(text, "postal_code", l.postalCode)
	addOptional(text, "state", l.state)
	text.add("country", l.country)
	text.add("coordinates", l.coordinates)
	text.addList("related_locations", len(l.relatedLocations))
	addOptional(text, "parking_type", l.parkingType)
	text.addList("evses", len(l.evses))
	text.addList("parking_places", len(l.parkingPlaces))
	text.addList("directions", len(l.directions))
	addOptional(text, "operator", l.operator)
	addOptional(text, "suboperator", l.suboperator)
	addOptional(text, "owner", l.owner)
	text.addList("facilities", len(l.facilities))
	text.add("time_zone", l.timeZone)
	addOptional(text, "opening_times", l.openingTimes)
	text.addOptionalBool("charging_when_closed", l.chargingWhenClosed)
	text.addList("images", len(l.images))
	addOptional(text, "energy_mix", l.energyMix)
	addOptional(text, "help_phone", l.helpPhone)
	text.add("last_updated", l.lastUpdated)

	return text.String()
}
