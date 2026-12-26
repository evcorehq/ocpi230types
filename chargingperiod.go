package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingPeriod)(nil)

// ChargingPeriodFields holds the fields of a [ChargingPeriod]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type ChargingPeriodFields struct {
	// StartDateTime is start_date_time, DateTime, required: "Start timestamp
	// of the charging period. A period ends when the next period starts. The
	// last period ends when the session ends."
	StartDateTime DateTime
	// Dimensions is dimensions, items of type [CdrDimension], a list with at
	// least one item: "List of relevant values for this charging period."
	Dimensions []CdrDimension
	// TariffId is tariff_id, CiString(36), optional: "Unique identifier of
	// the Tariff that is relevant for this Charging Period. If not provided,
	// no Tariff is relevant during this period."
	TariffId *CiString36
}

// ChargingPeriod is the OCPI 2.3.0 class ChargingPeriod: "A Charging Period
// consists of a start timestamp and a list of possible values that influence
// this period, for example: amount of energy charged this period, maximum
// current during this period etc."
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, ChargingPeriod class.
type ChargingPeriod struct {
	startDateTime DateTime
	dimensions    []CdrDimension
	tariffId      *CiString36
}

// NewChargingPeriod creates a [ChargingPeriod].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Dimensions is empty.
func NewChargingPeriod(fields ChargingPeriodFields) (ChargingPeriod, error) {
	err := checkNotEmpty(
		"dimensions", "CdrDimension", "CDRs, ChargingPeriod",
		len(fields.Dimensions),
	)
	if err != nil {
		return ChargingPeriod{}, err
	}

	return ChargingPeriod{
		startDateTime: fields.StartDateTime,
		dimensions:    copyList(fields.Dimensions),
		tariffId:      copyPointer(fields.TariffId),
	}, nil
}

// StartDateTime returns the field start_date_time.
func (c ChargingPeriod) StartDateTime() DateTime { return c.startDateTime }

// Dimensions returns a copy of the field dimensions.
func (c ChargingPeriod) Dimensions() []CdrDimension {
	return copyList(c.dimensions)
}

// TariffId returns a copy of the field tariff_id, or nil if it is absent.
func (c ChargingPeriod) TariffId() *CiString36 {
	return copyPointer(c.tariffId)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c ChargingPeriod) String() string {
	text := newClassText("ChargingPeriod")
	text.add("start_date_time", c.startDateTime)
	text.addList("dimensions", len(c.dimensions))
	addOptional(text, "tariff_id", c.tariffId)

	return text.String()
}
