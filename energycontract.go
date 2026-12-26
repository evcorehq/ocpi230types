package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EnergyContract)(nil)

// EnergyContractFields holds the fields of an [EnergyContract]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type EnergyContractFields struct {
	// SupplierName is supplier_name, string(64), required: "Name of the
	// energy supplier for this token."
	SupplierName String64
	// ContractId is contract_id, string(64), optional: "Contract ID at the
	// energy supplier, that belongs to the owner of this token."
	ContractId *String64
}

// EnergyContract is the OCPI 2.3.0 class EnergyContract: "Information about a
// energy contract that belongs to a Token so a driver could use his/her own
// energy contract when charging at a Charge Point."
//
// Do not compare two EnergyContract values with ==, because an optional field
// is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, EnergyContract class.
type EnergyContract struct {
	supplierName String64
	contractId   *String64
}

// NewEnergyContract creates an [EnergyContract]. The spec states no rule
// between the fields, so the error is always nil.
func NewEnergyContract(fields EnergyContractFields) (EnergyContract, error) {
	return EnergyContract{
		supplierName: fields.SupplierName,
		contractId:   copyPointer(fields.ContractId),
	}, nil
}

// SupplierName returns the field supplier_name.
func (e EnergyContract) SupplierName() String64 { return e.supplierName }

// ContractId returns a copy of the field contract_id, or nil if it is absent.
func (e EnergyContract) ContractId() *String64 {
	return copyPointer(e.contractId)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (e EnergyContract) String() string {
	text := newClassText("EnergyContract")
	text.add("supplier_name", e.supplierName)
	addOptional(text, "contract_id", e.contractId)

	return text.String()
}
