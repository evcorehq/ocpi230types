//go:build !unit && !integration

package ocpi230types_test

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// missingTypes lists the classes and the enums of the spec that the package
// does not have yet. The list only gets shorter: remove a name together with
// the change that adds its type.
const missingTypes = `
ActiveChargingProfile ActiveChargingProfileResult AdditionalGeoLocation
AllowedType AuthMethod AuthorizationInfo CDR CancelReservation Capability
CdrDimension CdrDimensionType CdrLocation CdrToken ChargingPeriod
ChargingPreferences ChargingPreferencesResponse ChargingProfile
ChargingProfilePeriod ChargingProfileResponse ChargingProfileResponseType
ChargingProfileResult ChargingProfileResultType ChargingRateUnit
ClearProfileResult ClientInfo CommandResponse CommandResponseType
CommandResult CommandResultType CommandType ConnectionStatus Connector
ConnectorCapability ConnectorFormat ConnectorType DayOfWeek EVSE EVSEParking
EVSEPosition EnergyContract EnergyMix EnergySource EnergySourceCategory
EnvironmentalImpact EnvironmentalImpactCategory ExceptionalPeriod Facility
GeoLocation Hours InvoiceReconciliationRecord Location LocationReferences
Parking ParkingDirection ParkingRestriction ParkingType PowerType
PriceComponent PriceLimit ProfileType PublishTokenType RegularHours
ReservationRestrictionType ReserveNow Session SessionStatus SetChargingProfile
SignedData SignedValue StartSession Status StatusSchedule StopSession Tariff
TariffDimensionType TariffElement TariffRestrictions TariffType TaxIncluded
Token TokenType UnlockConnector VehicleType WhitelistType
`

// specLength matches the length of a spec type, for example "(36)".
var specLength = regexp.MustCompile(`[(\[](\d+)[)\]]$`)

// goName returns the Go name of a property of the spec: "before_taxes" is
// BeforeTaxes.
func goName(property string) string {
	var name strings.Builder

	for word := range strings.SplitSeq(property, "_") {
		const first = 1

		name.WriteString(strings.ToUpper(word[:first]) + word[first:])
	}

	return name.String()
}

// goType returns the Go type of a field of the spec, without the package
// name: string(64) with cardinality ? is *String64.
func goType(field specField) string {
	base := specLength.ReplaceAllString(field.typ, "$1")

	switch {
	case strings.HasPrefix(base, "int"):
		base = "int"
	case base == "boolean":
		base = "bool"
	case strings.HasPrefix(base, "string"), base == "number":
		base = goName(base)
	default: // A class or an enum has the name that the spec gives it.
	}

	switch field.cardinality {
	case "?":
		return "*" + base
	case "*", "+":
		return "[]" + base
	default:
		return base
	}
}

// typeText returns the name of a Go type, without the package name.
func typeText(typ reflect.Type) string {
	return strings.ReplaceAll(typ.String(), "ocpi230types.", "")
}

// wantFields returns one line for each field that a class of the spec has:
// its Go name and its Go type.
func wantFields(class specClass) []string {
	lines := make([]string, len(class.fields))
	for i, field := range class.fields {
		lines[i] = goName(field.name) + space + goType(field)
	}

	return lines
}

// structFields returns the same lines for a struct of fields.
func structFields(fields reflect.Type) []string {
	lines := make([]string, fields.NumField())
	for i := range lines {
		field := fields.Field(i)
		lines[i] = field.Name + space + typeText(field.Type)
	}

	return lines
}

// accessors returns the same lines for the methods of a class. String is not
// an accessor. Go sorts the methods by name.
func accessors(class reflect.Type) []string {
	lines := make([]string, class.NumMethod())
	for i := range lines {
		method := class.Method(i)
		lines[i] = method.Name + space +
			typeText(method.Type.Out(resultValue))
	}

	return slices.DeleteFunc(lines, func(line string) bool {
		return line == "String string"
	})
}

// Every class of the package has the fields of its spec table, in the same
// order, and one accessor for each field.
func TestClasses_MatchTheSpec(t *testing.T) {
	t.Parallel()

	all := allConstructors()
	classes := all.classes()

	for _, spec := range readSpecTables(t).classes {
		class, exists := classes[spec.name]
		if !exists {
			continue
		}

		want := wantFields(spec)
		if got := structFields(all.fields(class)); !slices.Equal(got, want) {
			t.Errorf("%s: got fields %q, want %q", spec.name, got, want)
		}

		slices.Sort(want)

		if got := accessors(class); !slices.Equal(got, want) {
			t.Errorf("%s: got accessors %q, want %q", spec.name, got, want)
		}
	}
}

// The package has every class and enum of the spec, except missingTypes, and
// no others.
func TestTypes_AreThoseOfTheSpec(t *testing.T) {
	t.Parallel()

	tables := readSpecTables(t)
	got := strings.Fields(missingTypes)

	for name := range allConstructors().classes() {
		got = append(got, name)
	}

	for name := range enumChecks() {
		got = append(got, name)
	}

	want := tables.names()

	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
