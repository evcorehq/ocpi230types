package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EnergyMix)(nil)

// EnergyMixFields holds the fields of an [EnergyMix]. Create each value with
// its own constructor. A nil pointer leaves an optional field out.
type EnergyMixFields struct {
	// IsGreenEnergy is is_green_energy, boolean, required: "True if 100% from
	// regenerative sources. (CO2 and nuclear waste is zero)"
	IsGreenEnergy bool
	// EnergySources is energy_sources, items of type [EnergySource], a list
	// that can be empty: "Key-value pairs (enum + percentage) of energy
	// sources of this location's tariff."
	EnergySources []EnergySource
	// EnvironImpact is environ_impact, items of type [EnvironmentalImpact], a
	// list that can be empty: "Key-value pairs (enum + percentage) of nuclear
	// waste and CO2 exhaust of this location's tariff."
	EnvironImpact []EnvironmentalImpact
	// SupplierName is supplier_name, string(64), optional: "Name of the
	// energy supplier, delivering the energy for this location or tariff."
	SupplierName *String64
	// EnergyProductName is energy_product_name, string(64), optional: "Name
	// of the energy suppliers product/tariff plan used at this location."
	EnergyProductName *String64
}

// EnergyMix is the OCPI 2.3.0 class EnergyMix: "This type is used to specify
// the energy mix and environmental impact of the supplied energy at a location
// or in a tariff."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EnergyMix class.
type EnergyMix struct {
	isGreenEnergy     bool
	energySources     []EnergySource
	environImpact     []EnvironmentalImpact
	supplierName      *String64
	energyProductName *String64
}

// NewEnergyMix creates an [EnergyMix]. The spec states no rule between the
// fields, so the error is always nil.
func NewEnergyMix(fields EnergyMixFields) (EnergyMix, error) {
	return EnergyMix{
		isGreenEnergy:     fields.IsGreenEnergy,
		energySources:     copyList(fields.EnergySources),
		environImpact:     copyList(fields.EnvironImpact),
		supplierName:      copyPointer(fields.SupplierName),
		energyProductName: copyPointer(fields.EnergyProductName),
	}, nil
}

// IsGreenEnergy returns the field is_green_energy.
func (e EnergyMix) IsGreenEnergy() bool { return e.isGreenEnergy }

// EnergySources returns a copy of the field energy_sources, or nil if the list
// is empty.
func (e EnergyMix) EnergySources() []EnergySource {
	return copyList(e.energySources)
}

// EnvironImpact returns a copy of the field environ_impact, or nil if the list
// is empty.
func (e EnergyMix) EnvironImpact() []EnvironmentalImpact {
	return copyList(e.environImpact)
}

// SupplierName returns a copy of the field supplier_name, or nil if it is
// absent.
func (e EnergyMix) SupplierName() *String64 {
	return copyPointer(e.supplierName)
}

// EnergyProductName returns a copy of the field energy_product_name, or nil if
// it is absent.
func (e EnergyMix) EnergyProductName() *String64 {
	return copyPointer(e.energyProductName)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (e EnergyMix) String() string {
	text := newClassText("EnergyMix")
	text.addBool("is_green_energy", e.isGreenEnergy)
	text.addList("energy_sources", len(e.energySources))
	text.addList("environ_impact", len(e.environImpact))
	addOptional(text, "supplier_name", e.supplierName)
	addOptional(text, "energy_product_name", e.energyProductName)

	return text.String()
}
