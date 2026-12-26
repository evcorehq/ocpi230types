package ocpi230types

import (
	"errors"
	"slices"
)

// isCredit reports whether the fields are those of a Credit CDR.
func isCredit(fields *CDRFields) bool {
	return fields.Credit != nil && *fields.Credit
}

// checkCDRId checks the length of the id of a CDR that is not a Credit CDR.
func checkCDRId(fields *CDRFields) error {
	if isCredit(fields) || len(fields.Id.value) <= ciString36Max {
		return nil
	}

	return inField("id", refused(
		"CiString(39)", fields.Id.value,
		"Normal (non-credit) CDRs SHALL only have an ID with a maximum "+
			"length of 36", cdrSection,
	))
}

// checkCredit checks that a Credit CDR names the CDR that it credits.
func checkCredit(fields *CDRFields) error {
	if !isCredit(fields) || fields.CreditReferenceId != nil {
		return nil
	}

	return inField("credit_reference_id", refused(
		"CiString(39)", "", "Is required to be set for a Credit CDR",
		cdrSection,
	))
}

// checkCDRPeriods returns an error for each dimension that only a Session can
// have.
func checkCDRPeriods(periods []ChargingPeriod) error {
	sessionOnly := []CdrDimensionType{
		CdrDimensionTypeCurrent, CdrDimensionTypeEnergyExport,
		CdrDimensionTypeEnergyImport, CdrDimensionTypePower,
		CdrDimensionTypeStateOfCharge,
	}

	var errs []error

	for i, period := range periods {
		for j, dimension := range period.dimensions {
			if slices.Contains(sessionOnly, dimension.kind) {
				path := itemOf(chargingPeriodsField, i) + "." +
					itemOf("dimensions", j)
				errs = append(errs, inField(path+"."+typeField, refused(
					"CdrDimensionType", dimension.kind.String(),
					"SHALL only be used in Sessions", "CDRs, CdrDimensionType",
				)))
			}
		}
	}

	return errors.Join(errs...)
}
