package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ReserveNow)(nil)

// ReserveNowFields holds the fields of a [ReserveNow]. Create each value with
// its own constructor. A nil pointer leaves an optional field out.
type ReserveNowFields struct {
	// ResponseUrl is response_url, URL, required: "URL that the CommandResult
	// POST should be sent to."
	ResponseUrl URL
	// Token is token, [Token], required: "Token object for how to reserve
	// this Charge Point (and specific EVSE)."
	Token Token
	// ExpiryDate is expiry_date, DateTime, required: "The Date/Time when this
	// reservation ends, in UTC."
	ExpiryDate DateTime
	// ReservationId is reservation_id, CiString(36), required: "Reservation
	// id, unique for this reservation. If the Receiver (typically CPO) Point
	// already has a reservation that matches this reservationId for that
	// Location it will replace the reservation."
	ReservationId CiString36
	// LocationId is location_id, CiString(36), required: "Location.id of the
	// Location (belonging to the CPO this request is sent to) for which to
	// reserve an EVSE."
	LocationId CiString36
	// EvseUid is evse_uid, CiString(36), optional: "Optional EVSE.uid of the
	// EVSE of this Location if a specific EVSE has to be reserved."
	EvseUid *CiString36
	// AuthorizationReference is authorization_reference, CiString(36),
	// optional: "Reference to the authorization given by the eMSP, when
	// given, this reference will be provided in the relevant Session and/or
	// CDR."
	AuthorizationReference *CiString36
}

// ReserveNow is the OCPI 2.3.0 class ReserveNow: a request to reserve an EVSE
// for a Token.
//
// "The eMSP provides a Token that has to be used by the Charge Point."
//
// Do not compare two ReserveNow values with ==, because an optional field is a
// pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, ReserveNow class.
type ReserveNow struct {
	responseUrl            URL
	token                  Token
	expiryDate             DateTime
	reservationId          CiString36
	locationId             CiString36
	evseUid                *CiString36
	authorizationReference *CiString36
}

// NewReserveNow creates a [ReserveNow]. The spec states no rule between the
// fields, so the error is always nil.
func NewReserveNow(fields ReserveNowFields) (ReserveNow, error) {
	return ReserveNow{
		responseUrl:            fields.ResponseUrl,
		token:                  fields.Token,
		expiryDate:             fields.ExpiryDate,
		reservationId:          fields.ReservationId,
		locationId:             fields.LocationId,
		evseUid:                copyPointer(fields.EvseUid),
		authorizationReference: copyPointer(fields.AuthorizationReference),
	}, nil
}

// ResponseUrl returns the field response_url.
func (r ReserveNow) ResponseUrl() URL { return r.responseUrl }

// Token returns the field token.
func (r ReserveNow) Token() Token { return r.token }

// ExpiryDate returns the field expiry_date.
func (r ReserveNow) ExpiryDate() DateTime { return r.expiryDate }

// ReservationId returns the field reservation_id.
func (r ReserveNow) ReservationId() CiString36 { return r.reservationId }

// LocationId returns the field location_id.
func (r ReserveNow) LocationId() CiString36 { return r.locationId }

// EvseUid returns a copy of the field evse_uid, or nil if it is absent.
func (r ReserveNow) EvseUid() *CiString36 { return copyPointer(r.evseUid) }

// AuthorizationReference returns a copy of the field authorization_reference,
// or nil if it is absent.
func (r ReserveNow) AuthorizationReference() *CiString36 {
	return copyPointer(r.authorizationReference)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (r ReserveNow) String() string {
	text := newClassText("ReserveNow")
	text.add("response_url", r.responseUrl)
	text.add("token", r.token)
	text.add("expiry_date", r.expiryDate)
	text.add("reservation_id", r.reservationId)
	text.add("location_id", r.locationId)
	addOptional(text, "evse_uid", r.evseUid)
	addOptional(text, "authorization_reference", r.authorizationReference)

	return text.String()
}
