package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CancelReservation)(nil)

// CancelReservationFields holds the fields of a [CancelReservation]. Create
// each value with its own constructor.
type CancelReservationFields struct {
	// ResponseUrl is response_url, URL, required: "URL that the CommandResult
	// POST should be sent to."
	ResponseUrl URL
	// ReservationId is reservation_id, CiString(36), required: "Reservation
	// id, unique for this reservation. If the Charge Point already has a
	// reservation that matches this reservationId the Charge Point will
	// replace the reservation."
	ReservationId CiString36
}

// CancelReservation is the OCPI 2.3.0 class CancelReservation: a request to
// cancel a reservation.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CancelReservation class.
type CancelReservation struct {
	responseUrl   URL
	reservationId CiString36
}

// NewCancelReservation creates a [CancelReservation]. The spec states no rule
// between the fields, so the error is always nil.
func NewCancelReservation(
	fields CancelReservationFields,
) (CancelReservation, error) {
	return CancelReservation{
		responseUrl:   fields.ResponseUrl,
		reservationId: fields.ReservationId,
	}, nil
}

// ResponseUrl returns the field response_url.
func (c CancelReservation) ResponseUrl() URL { return c.responseUrl }

// ReservationId returns the field reservation_id.
func (c CancelReservation) ReservationId() CiString36 { return c.reservationId }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c CancelReservation) String() string {
	text := newClassText("CancelReservation")
	text.add("response_url", c.responseUrl)
	text.add("reservation_id", c.reservationId)

	return text.String()
}
