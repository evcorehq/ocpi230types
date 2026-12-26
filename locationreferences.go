package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*LocationReferences)(nil)

// LocationReferencesFields holds the fields of a [LocationReferences]. Create
// each value with its own constructor.
type LocationReferencesFields struct {
	// LocationId is location_id, CiString(36), required: "Unique identifier
	// for the location."
	LocationId CiString36
	// EvseUids is evse_uids, items of type CiString(36), a list that can be
	// empty: "Unique identifiers for EVSEs within the CPO's platform for the
	// EVSE within the given location."
	EvseUids []CiString36
}

// LocationReferences is the OCPI 2.3.0 class LocationReferences: "References
// to location details."
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, LocationReferences class.
type LocationReferences struct {
	locationId CiString36
	evseUids   []CiString36
}

// NewLocationReferences creates a [LocationReferences]. The spec states no
// rule between the fields, so the error is always nil.
func NewLocationReferences(
	fields LocationReferencesFields,
) (LocationReferences, error) {
	return LocationReferences{
		locationId: fields.LocationId,
		evseUids:   copyList(fields.EvseUids),
	}, nil
}

// LocationId returns the field location_id.
func (l LocationReferences) LocationId() CiString36 { return l.locationId }

// EvseUids returns a copy of the field evse_uids, or nil if the list is empty.
func (l LocationReferences) EvseUids() []CiString36 {
	return copyList(l.evseUids)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (l LocationReferences) String() string {
	text := newClassText("LocationReferences")
	text.add("location_id", l.locationId)
	text.addList("evse_uids", len(l.evseUids))

	return text.String()
}
