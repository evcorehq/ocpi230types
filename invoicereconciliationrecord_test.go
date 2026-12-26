//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestClientInfo(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.ClientInfoFields{
		PartyId:     create(t, ocpi230types.NewCiString3, "EXA"),
		CountryCode: create(t, ocpi230types.NewCiString2, "NL"),
		Role:        "",
		Status:      "ONLINE",
		LastUpdated: create(t, ocpi230types.NewDateTime, updated),
	}

	_, err := ocpi230types.NewClientInfo(fields)
	checkErrors(t, err, "role"+empty, "status")

	fields.Role = ocpi230types.RoleCPO
	fields.Status = ocpi230types.ConnectionStatusConnected

	checkString(t, create(t, ocpi230types.NewClientInfo, fields),
		"ClientInfo{party_id: EXA, country_code: NL, role: CPO, "+
			"status: CONNECTED, last_updated: "+updated+"}")
}

func TestInvoiceReconciliationRecord(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.InvoiceReconciliationRecordFields{
		CountryCode: create(t, ocpi230types.NewCiString2, "NL"),
		PartyId:     create(t, ocpi230types.NewCiString3, "EXA"),
		Id:          create(t, ocpi230types.NewCiString36, "IRR1"),
		InvoiceId:   create(t, ocpi230types.NewCiString255, "INV-1"),
		Cdrs:        nil,
		LastUpdated: create(t, ocpi230types.NewDateTime, updated),
	}

	_, err := ocpi230types.NewInvoiceReconciliationRecord(fields)
	checkErrors(t, err, "cdrs"+empty)

	fields.Cdrs = []ocpi230types.CiString36{fields.Id}

	checkString(t,
		create(t, ocpi230types.NewInvoiceReconciliationRecord, fields),
		"InvoiceReconciliationRecord{country_code: NL, party_id: EXA, "+
			"id: IRR1, invoice_id: INV-1, cdrs: [1 items], last_updated: "+
			updated+"}")
}
