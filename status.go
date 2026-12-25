package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Status("")

// Status is the OCPI 2.3.0 enum Status: "The status of an EVSE."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Status enum.
type Status string

// The values of [Status], as OCPI 2.3.0 Edition 2 lists them in Locations,
// Status enum.
const (
	// StatusAvailable is "AVAILABLE": "The EVSE/Connector is able to start a
	// new charging session."
	StatusAvailable Status = "AVAILABLE"
	// StatusBlocked is "BLOCKED": "The EVSE/Connector is not accessible
	// because of a physical barrier, i.e. a car."
	StatusBlocked Status = "BLOCKED"
	// StatusCharging is "CHARGING": "The EVSE/Connector is in use."
	StatusCharging Status = "CHARGING"
	// StatusInoperative is "INOPERATIVE": "The EVSE/Connector is not yet
	// active, or temporarily not available for use, but not broken or
	// defect."
	StatusInoperative Status = "INOPERATIVE"
	// StatusOutOfOrder is "OUTOFORDER": "The EVSE/Connector is currently out
	// of order, some part/components may be broken/defect."
	StatusOutOfOrder Status = "OUTOFORDER"
	// StatusPlanned is "PLANNED": "The EVSE/Connector is planned, will be
	// operating soon."
	StatusPlanned Status = "PLANNED"
	// StatusRemoved is "REMOVED": "The EVSE/Connector was
	// discontinued/removed."
	StatusRemoved Status = "REMOVED"
	// StatusReserved is "RESERVED": "The EVSE/Connector is reserved for a
	// particular EV driver and is unavailable for other drivers."
	StatusReserved Status = "RESERVED"
	// StatusUnknown is "UNKNOWN": "No status information available (also used
	// when offline)."
	StatusUnknown Status = "UNKNOWN"
)

// IsValid reports whether the spec lists the value.
func (s Status) IsValid() bool {
	switch s {
	case StatusAvailable, StatusBlocked, StatusCharging, StatusInoperative,
		StatusOutOfOrder, StatusPlanned, StatusRemoved, StatusReserved,
		StatusUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s Status) String() string { return string(s) }

// ParseStatus returns the [Status] whose value is exactly input. The match is
// case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseStatus(input string) (Status, error) {
	return parseEnum[Status](
		input, "Status", "Locations, Status",
	)
}
