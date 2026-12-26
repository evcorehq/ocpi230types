package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EnergySource)(nil)

// EnergySourceFields holds the fields of an [EnergySource]. Create each value
// with its own constructor.
type EnergySourceFields struct {
	// Source is source, [EnergySourceCategory], required: "The type of energy
	// source."
	Source EnergySourceCategory
	// Percentage is percentage, number, required: "Percentage of this source
	// (0-100) in the mix."
	Percentage Number
}

// EnergySource is the OCPI 2.3.0 class EnergySource: "Key-value pairs (enum +
// percentage) of energy sources."
//
// The spec says that the percentages of all sources "should add up to 100
// percent". No constructor checks it.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EnergySource class.
type EnergySource struct {
	source     EnergySourceCategory
	percentage Number
}

// NewEnergySource creates an [EnergySource].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Source is empty.
//   - [ErrInvalidValue] if the spec does not list Source.
//   - ErrInvalidValue if Percentage is not between 0 and 100.
func NewEnergySource(fields EnergySourceFields) (EnergySource, error) {
	err := errors.Join(
		checkEnum("source", fields.Source, ParseEnergySourceCategory),
		checkPercentage(
			"percentage", fields.Percentage, "Locations, EnergySource",
		),
	)
	if err != nil {
		return EnergySource{}, err
	}

	return EnergySource{
		source:     fields.Source,
		percentage: fields.Percentage,
	}, nil
}

// Source returns the field source.
func (e EnergySource) Source() EnergySourceCategory { return e.source }

// Percentage returns the field percentage.
func (e EnergySource) Percentage() Number { return e.percentage }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (e EnergySource) String() string {
	text := newClassText("EnergySource")
	text.add("source", e.source)
	text.add("percentage", e.percentage)

	return text.String()
}
