package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffType("")

// TariffType is the OCPI 2.3.0 enum TariffType: the kind of sessions for which
// a Tariff is valid.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, TariffType enum.
type TariffType string

// The values of [TariffType], as OCPI 2.3.0 Edition 2 lists them in Tariffs,
// TariffType enum.
const (
	// TariffTypeAdHocPayment is "AD_HOC_PAYMENT": "Used to describe that a
	// Tariff is valid when ad-hoc payment is used at the Charge Point (for
	// example: Debit or Credit card payment terminal)."
	TariffTypeAdHocPayment TariffType = "AD_HOC_PAYMENT"
	// TariffTypeProfileCheap is "PROFILE_CHEAP": "Used to describe that a
	// Tariff is valid when Charging Preference: CHEAP is set for the
	// session."
	TariffTypeProfileCheap TariffType = "PROFILE_CHEAP"
	// TariffTypeProfileFast is "PROFILE_FAST": "Used to describe that a
	// Tariff is valid when Charging Preference: FAST is set for the session."
	TariffTypeProfileFast TariffType = "PROFILE_FAST"
	// TariffTypeProfileGreen is "PROFILE_GREEN": "Used to describe that a
	// Tariff is valid when Charging Preference: GREEN is set for the
	// session."
	TariffTypeProfileGreen TariffType = "PROFILE_GREEN"
	// TariffTypeRegular is "REGULAR": "Used to describe that a Tariff is
	// valid when using an RFID, without any Charging Preference, or when
	// Charging Preference: REGULAR is set for the session."
	TariffTypeRegular TariffType = "REGULAR"
)

// IsValid reports whether the spec lists the value.
func (t TariffType) IsValid() bool {
	switch t {
	case TariffTypeAdHocPayment, TariffTypeProfileCheap, TariffTypeProfileFast,
		TariffTypeProfileGreen, TariffTypeRegular:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffType) String() string { return string(t) }

// ParseTariffType returns the [TariffType] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseTariffType(input string) (TariffType, error) {
	return parseEnum[TariffType](
		input, "TariffType", "Tariffs, TariffType",
	)
}
