//go:build !functional && !integration

package ocpi230types_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestEnergySource(t *testing.T) {
	t.Parallel()

	const solar = ocpi230types.EnergySourceCategorySolar

	for percentage, want := range map[string][]string{
		"0":       {},
		"35.9":    {},
		"100.0":   {},
		"100.001": {"percentage"},
		"-0.1":    {"percentage"},
	} {
		source, err := ocpi230types.NewEnergySource(
			ocpi230types.EnergySourceFields{
				Source:     solar,
				Percentage: create(t, ocpi230types.NewNumber, percentage),
			},
		)
		checkErrors(t, err, want...)

		if err == nil && source.Source() != solar {
			t.Errorf(mismatch, source, solar)
		}
	}

	var fields ocpi230types.EnergySourceFields

	_, err := ocpi230types.NewEnergySource(fields)
	checkErrors(t, err, "source"+empty)
}

func TestEnergyMix(t *testing.T) {
	t.Parallel()

	number := create(t, ocpi230types.NewNumber, "50")
	source := create(t, ocpi230types.NewEnergySource,
		ocpi230types.EnergySourceFields{
			Source:     ocpi230types.EnergySourceCategoryWind,
			Percentage: number,
		})
	impact := create(t, ocpi230types.NewEnvironmentalImpact,
		ocpi230types.EnvironmentalImpactFields{
			Category: ocpi230types.EnvironmentalImpactCategoryNuclearWaste,
			Amount:   number,
		})
	supplier := create(t, ocpi230types.NewString64, "Supplier")
	product := create(t, ocpi230types.NewString64, "Product")
	mix := create(t, ocpi230types.NewEnergyMix, ocpi230types.EnergyMixFields{
		IsGreenEnergy:     true,
		EnergySources:     []ocpi230types.EnergySource{source},
		EnvironImpact:     []ocpi230types.EnvironmentalImpact{impact},
		SupplierName:      &supplier,
		EnergyProductName: &product,
	})

	if !mix.IsGreenEnergy() || *mix.SupplierName() != supplier ||
		*mix.EnergyProductName() != product ||
		!slices.Contains(mix.EnergySources(), source) ||
		!slices.Contains(mix.EnvironImpact(), impact) {
		t.Errorf("got %v", mix)
	}

	checkString(t, source.Percentage(), number.String())
	checkString(t, impact.Amount(), number.String())
	checkString(t, impact.Category(), "NUCLEAR_WASTE")
	checkString(t, source, "EnergySource{source: WIND, percentage: 50}")
	checkString(t, impact,
		"EnvironmentalImpact{category: NUCLEAR_WASTE, amount: 50}")
	checkString(t, mix, "EnergyMix{is_green_energy: true, "+
		"energy_sources: [1 items], environ_impact: [1 items], "+
		"supplier_name: Supplier, energy_product_name: Product}")
}

func TestNewEnvironmentalImpact_ChecksTheCategory(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.EnvironmentalImpactFields

	fields.Category = "\n"
	_, err := ocpi230types.NewEnvironmentalImpact(fields)
	checkErrors(t, err, "category")
}
