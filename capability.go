package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Capability("")

// Capability is the OCPI 2.3.0 OpenEnum Capability: "The capabilities of an
// EVSE."
//
// An EVSE with a payment terminal has a combination of CHIP_CARD_SUPPORT,
// CONTACTLESS_CARD_SUPPORT, CREDIT_CARD_PAYABLE, DEBIT_CARD_PAYABLE and
// PED_TERMINAL.
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Capability OpenEnum.
type Capability string

// The values of [Capability] that OCPI 2.3.0 Edition 2 lists in Locations,
// Capability OpenEnum.
const (
	// CapabilityChargingProfileCapable is "CHARGING_PROFILE_CAPABLE": "The
	// EVSE supports charging profiles."
	CapabilityChargingProfileCapable Capability = "CHARGING_PROFILE_CAPABLE"
	// CapabilityChargingPreferencesCapable is "CHARGING_PREFERENCES_CAPABLE":
	// "The EVSE supports charging preferences."
	CapabilityChargingPreferencesCapable Capability = "CHARGING_PREFERENCES_CAPABLE"
	// CapabilityChipCardSupport is "CHIP_CARD_SUPPORT": "EVSE has a payment
	// terminal that supports chip cards."
	CapabilityChipCardSupport Capability = "CHIP_CARD_SUPPORT"
	// CapabilityContactlessCardSupport is "CONTACTLESS_CARD_SUPPORT": "EVSE
	// has a payment terminal that supports contactless cards."
	CapabilityContactlessCardSupport Capability = "CONTACTLESS_CARD_SUPPORT"
	// CapabilityCreditCardPayable is "CREDIT_CARD_PAYABLE": "EVSE has a
	// payment terminal that makes it possible to pay for charging using a
	// credit card."
	CapabilityCreditCardPayable Capability = "CREDIT_CARD_PAYABLE"
	// CapabilityDebitCardPayable is "DEBIT_CARD_PAYABLE": "EVSE has a payment
	// terminal that makes it possible to pay for charging using a debit
	// card."
	CapabilityDebitCardPayable Capability = "DEBIT_CARD_PAYABLE"
	// CapabilityPEDTerminal is "PED_TERMINAL": "EVSE has a payment terminal
	// with a pin-code entry device."
	CapabilityPEDTerminal Capability = "PED_TERMINAL"
	// CapabilityRemoteStartStopCapable is "REMOTE_START_STOP_CAPABLE": "The
	// EVSE can remotely be started/stopped."
	CapabilityRemoteStartStopCapable Capability = "REMOTE_START_STOP_CAPABLE"
	// CapabilityReservable is "RESERVABLE": "The EVSE can be reserved."
	CapabilityReservable Capability = "RESERVABLE"
	// CapabilityRFIDReader is "RFID_READER": "Charging at this EVSE can be
	// authorized with an RFID token."
	CapabilityRFIDReader Capability = "RFID_READER"
	// CapabilityStartSessionConnectorRequired is
	// "START_SESSION_CONNECTOR_REQUIRED": "When a StartSession is sent to
	// this EVSE, the MSP is required to add the optional connector_id field
	// in the StartSession object."
	CapabilityStartSessionConnectorRequired Capability = "START_SESSION_CONNECTOR_REQUIRED"
	// CapabilityTokenGroupCapable is "TOKEN_GROUP_CAPABLE": "This EVSE
	// supports token groups, two or more tokens work as one, so that a
	// session can be started with one token and stopped with another (handy
	// when a card and key-fob are given to the EV-driver)."
	//
	//nolint:gosec // Not a credential.
	CapabilityTokenGroupCapable Capability = "TOKEN_GROUP_CAPABLE"
	// CapabilityUnlockCapable is "UNLOCK_CAPABLE": "Connectors have
	// mechanical lock that can be requested by the eMSP to be unlocked."
	CapabilityUnlockCapable Capability = "UNLOCK_CAPABLE"
)

// IsKnown reports whether the spec lists the value.
func (c Capability) IsKnown() bool {
	switch c {
	case CapabilityChargingProfileCapable,
		CapabilityChargingPreferencesCapable, CapabilityChipCardSupport,
		CapabilityContactlessCardSupport, CapabilityCreditCardPayable,
		CapabilityDebitCardPayable, CapabilityPEDTerminal,
		CapabilityRemoteStartStopCapable, CapabilityReservable,
		CapabilityRFIDReader, CapabilityStartSessionConnectorRequired,
		CapabilityTokenGroupCapable, CapabilityUnlockCapable:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c Capability) String() string { return string(c) }

// ParseCapability returns the [Capability] whose value is input. It accepts a
// value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseCapability(input string) (Capability, error) {
	return parseOpenEnum[Capability](
		input, "Capability", "Locations, Capability",
	)
}
