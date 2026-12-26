package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EnvironmentalImpact)(nil)

// EnvironmentalImpactFields holds the fields of an [EnvironmentalImpact].
// Create each value with its own constructor.
type EnvironmentalImpactFields struct {
	// Category is category, [EnvironmentalImpactCategory], required: "The
	// environmental impact category of this value."
	Category EnvironmentalImpactCategory
	// Amount is amount, number, required: "Amount of this portion in g/kWh."
	Amount Number
}

// EnvironmentalImpact is the OCPI 2.3.0 class EnvironmentalImpact: "Amount of
// waste produced/emitted per kWh."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EnvironmentalImpact class.
type EnvironmentalImpact struct {
	category EnvironmentalImpactCategory
	amount   Number
}

// NewEnvironmentalImpact creates an [EnvironmentalImpact].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Category is not text that
//     [ParseEnvironmentalImpactCategory] accepts.
func NewEnvironmentalImpact(
	fields EnvironmentalImpactFields,
) (EnvironmentalImpact, error) {
	err := checkEnum(
		"category", fields.Category, ParseEnvironmentalImpactCategory,
	)
	if err != nil {
		return EnvironmentalImpact{}, err
	}

	return EnvironmentalImpact{
		category: fields.Category,
		amount:   fields.Amount,
	}, nil
}

// Category returns the field category.
func (e EnvironmentalImpact) Category() EnvironmentalImpactCategory {
	return e.category
}

// Amount returns the field amount.
func (e EnvironmentalImpact) Amount() Number { return e.amount }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (e EnvironmentalImpact) String() string {
	text := newClassText("EnvironmentalImpact")
	text.add("category", e.category)
	text.add("amount", e.amount)

	return text.String()
}
