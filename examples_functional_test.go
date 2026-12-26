//go:build !unit && !integration

package ocpi230types_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

var (
	errMissing = errors.New("missing required field")
	errUnknown = errors.New("unknown field")
	errKind    = errors.New("wrong kind of JSON value")
	errChanged = errors.New("the accessor returns another value")
)

// read builds a value of the type want from a decoded JSON value, with the
// constructors of the package. It exists only for the tests: the transport
// library holds the real JSON code.
func (c constructors) read(
	want reflect.Type, input any,
) (reflect.Value, error) {
	//nolint:exhaustive // Other kinds have a constructor.
	switch want.Kind() {
	case reflect.Pointer:
		return c.readPointer(want, input)
	case reflect.Slice:
		return c.readList(want, input)
	case reflect.Int:
		return readInt(input)
	case reflect.Bool:
		return readBool(input)
	default:
		return c.readWithConstructor(want, input)
	}
}

// readPointer reads the value of an optional field.
func (c constructors) readPointer(
	want reflect.Type, input any,
) (reflect.Value, error) {
	value, err := c.read(want.Elem(), input)
	if err != nil {
		return value, err
	}

	pointer := reflect.New(want.Elem())
	pointer.Elem().Set(value)

	return pointer, nil
}

// readList reads a JSON array.
func (c constructors) readList(
	want reflect.Type, input any,
) (reflect.Value, error) {
	items, isList := input.([]any)
	if !isList {
		return reflect.Value{}, errKind
	}

	list := reflect.MakeSlice(want, len(items), len(items))

	for index, item := range items {
		value, err := c.read(want.Elem(), item)
		if err != nil {
			return value, fmt.Errorf("[%d]: %w", index, err)
		}

		list.Index(index).Set(value)
	}

	return list, nil
}

// readInt reads a JSON number without a fraction.
func readInt(input any) (reflect.Value, error) {
	number, isNumber := input.(json.Number)
	if !isNumber {
		return reflect.Value{}, errKind
	}

	value, err := number.Int64()
	if err != nil {
		return reflect.Value{}, fmt.Errorf("integer: %w", err)
	}

	return reflect.ValueOf(int(value)), nil
}

// readBool reads a JSON boolean.
func readBool(input any) (reflect.Value, error) {
	value, isBool := input.(bool)
	if !isBool {
		return reflect.Value{}, errKind
	}

	return reflect.ValueOf(value), nil
}

// readWithConstructor calls the constructor of the type want. A class takes a
// JSON object, [ocpi230types.Number] takes a JSON number, and any other type
// takes a JSON string.
func (c constructors) readWithConstructor(
	want reflect.Type, input any,
) (reflect.Value, error) {
	var argument reflect.Value

	isNumber := want == reflect.TypeFor[ocpi230types.Number]()

	switch value := input.(type) {
	case map[string]any:
		if c.classes()[want.Name()] == nil {
			return reflect.Value{}, errKind
		}

		fields, err := c.readFields(c.fields(want), value)
		if err != nil {
			return fields, err
		}

		argument = fields
	case json.Number:
		argument = reflect.ValueOf(value.String())
	case string:
		argument = reflect.ValueOf(value)
	default: // An array, a boolean or null.
		return reflect.Value{}, errKind
	}

	constructor := c[want]
	_, gotNumber := input.(json.Number)

	if gotNumber != isNumber ||
		argument.Type() != constructor.Type().In(onlyInput) {
		return reflect.Value{}, errKind
	}

	results := constructor.Call([]reflect.Value{argument})

	err, failed := reflect.TypeAssert[error](results[resultError])
	if failed {
		return reflect.Value{}, err
	}

	return results[resultValue], checkAccessors(results[resultValue], argument)
}

// checkAccessors returns an error if an accessor of a class does not return
// the value that its constructor got in fields. Any other type has no fields
// to compare.
func checkAccessors(class, fields reflect.Value) error {
	if fields.Kind() != reflect.Struct {
		return nil
	}

	for field, want := range fields.Fields() {
		got := class.MethodByName(field.Name).Call(nil)[resultValue]

		bothEmpty := want.Kind() == reflect.Slice &&
			want.Len()+got.Len() == noLength
		if !bothEmpty && !reflect.DeepEqual(got.Interface(), want.Interface()) {
			return fmt.Errorf("%s: %w", field.Name, errChanged)
		}
	}

	return nil
}

// readFields reads a JSON object into the struct of fields want.
func (c constructors) readFields(
	want reflect.Type, object map[string]any,
) (reflect.Value, error) {
	fields := reflect.New(want).Elem()
	names := make([]string, noLength, len(object))

	for property, input := range object {
		name := goName(property)
		names = append(names, name)

		field := fields.FieldByName(name)
		if !field.IsValid() {
			return fields, fmt.Errorf("%s: %w", property, errUnknown)
		}

		value, err := c.read(field.Type(), input)
		if err != nil {
			return fields, fmt.Errorf("%s: %w", property, err)
		}

		field.Set(value)
	}

	return fields, checkRequired(want, names)
}

// checkRequired returns an error if a field of the struct want that is neither
// optional nor a list is not in names.
func checkRequired(want reflect.Type, names []string) error {
	for field := range want.Fields() {
		kind := field.Type.Kind()
		required := kind != reflect.Pointer && kind != reflect.Slice

		if required && !slices.Contains(names, field.Name) {
			return fmt.Errorf("%s: %w", field.Name, errMissing)
		}
	}

	return nil
}

// readJSON decodes text and builds a value of the class name from the part of
// it at path. A path holds the property names, separated by spaces. Each item
// of an array on the way is read.
func (c constructors) readJSON(name string, text []byte, path string) error {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()

	var document any

	err := decoder.Decode(&document)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	parts := []any{document}
	for property := range strings.FieldsSeq(path) {
		parts = valuesOf(parts, property)
	}

	if len(parts) == noLength {
		return errMissing
	}

	for _, part := range parts {
		_, err := c.read(c.classes()[name], part)
		if err != nil {
			return err
		}
	}

	return nil
}

// valuesOf returns the value of property in each object of parts. It replaces
// an array by its items.
func valuesOf(parts []any, property string) []any {
	var found []any

	for _, part := range parts {
		object, isObject := part.(map[string]any)
		if !isObject {
			continue
		}

		if items, isList := object[property].([]any); isList {
			found = append(found, items...)
		} else {
			found = append(found, object[property])
		}
	}

	return found
}

// example is an object of a class in an example of the spec. The path leads to
// the object, and is empty if the object is the whole example.
type example struct{ file, class, path string }

// examples returns the objects of the spec examples that the constructors
// accept, apart from the Tariff examples.
func examples() []example {
	const (
		cdr     = "cdr_example"
		details = "BusinessDetails"
		roles   = "roles business_details"
		price   = "Price"
		period  = "ChargingPeriod"
		periods = "charging_periods"
		data    = "data"
		cost    = "total_cost"
		energy  = "EnergyMix"
		mix     = "energy_mix"
		hours   = "Hours"
		opening = "opening_times"

		location = "Location"
		session  = "Session"
		token    = "Token"
	)

	return []example{
		{cdr, price, cost},
		{cdr, "CdrLocation", "cdr_location"},
		{cdr, "CdrToken", "cdr_token"},
		{cdr, period, periods},
		{"credentials_example", details, roles},
		{"credentials_example2", details, roles},
		{"credentials_example3", details, roles},
		{"credentials_example4", details, roles},
		{"location_example", location, ""},
		{"location_example_uc2_destination_charger", location, ""},
		{
			"location_example_uc3_destination_charger_not_published",
			location, "",
		},
		{"location_example_uc4_limited_visibility", location, ""},
		{"location_example_uc5_home_charge_point", location, ""},
		{"location_energymix_example_complete", energy, mix},
		{"location_energymix_example_energy_provider", energy, mix},
		{"location_energymix_example_simple", energy, mix},
		{"location_example_parking_garage_opening_hours", location, ""},
		{"location_hours_247_open_exception_closing", hours, ""},
		{"location_hours_opening_hours_with_exceptional_closing", hours, ""},
		{"location_hours_opening_hours_with_exceptional_opening", hours, ""},
		{"location_regularhours_example", hours, opening},
		{"session_example_1_simple_start", session, ""},
		{"session_example_2_short_finished", session, ""},
		{"session_patch_example_charging_period", price, cost},
		{"session_patch_example_charging_period", period, periods},
		{"session_patch_example_total_cost", price, cost},
		{"token_example_1_app_user", token, ""},
		{"token_example_2_full_rfid", token, ""},
		{"token_put_example", token, ""},
		{"transport_and_format_get_token_example", token, data},
		{"transport_and_format_get_token_list_example", token, data},
		{"type_displaytext_example", "DisplayText", ""},
	}
}

// Every constructor accepts the examples of the spec.
func TestExamples_AreAccepted(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	for _, example := range examples() {
		path := filepath.Join(specFolder, "examples", example.file+".json")

		text, err := os.ReadFile(path) //nolint:gosec // A file of testdata.
		if err != nil {
			t.Fatal(err)
		}

		err = all.readJSON(example.class, text, example.path)
		if err != nil {
			t.Errorf("%s: %v", example.file, err)
		}
	}
}

// Every Tariff example is accepted, apart from tariff_put_example, which is in
// TestExamples_BadOnesAreRefused.
func TestExamples_TariffsAreAccepted(t *testing.T) {
	t.Parallel()

	const count = 22

	all := allConstructors()

	files, err := filepath.Glob(
		filepath.Join(specFolder, "examples", "tariff*.json"),
	)
	if err != nil || len(files) != count {
		t.Fatalf("got %d files, want %d: %v", len(files), count, err)
	}

	for _, file := range files {
		if strings.HasSuffix(file, "tariff_put_example.json") {
			continue
		}

		text, err := os.ReadFile(file) //nolint:gosec // A file of testdata.
		if err != nil {
			t.Fatal(err)
		}

		err = all.readJSON("Tariff", text, "")
		if err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
}

// badExamples returns the class of each example that breaks the rules of the
// spec. In the EVSE, the Connector has no power_type, and floor is not a field.
// The Tariff has no last_updated. The Tariff in the CDR has no tax_included.
func badExamples() map[string]string {
	return map[string]string{
		"cdr_example.json":                   "CDR",
		"location_put_example_add_evse.json": "EVSE",
		"tariff_put_example.json":            "Tariff",
	}
}

// No constructor accepts an example that breaks the rules of the spec.
func TestExamples_BadOnesAreRefused(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	for file, class := range badExamples() {
		path := filepath.Join(specFolder, "examples", file)

		text, err := os.ReadFile(path) //nolint:gosec // A file of testdata.
		if err != nil {
			t.Fatal(err)
		}

		err = all.readJSON(class, text, "")
		if !errors.Is(err, errMissing) && !errors.Is(err, errUnknown) &&
			!errors.Is(err, errKind) {
			t.Errorf("%s: got %v, want an error of the reader", file, err)
		}
	}
}

// The tests read every example of the spec, apart from those without a whole
// object of a class in the package.
func TestExamples_AreAllRead(t *testing.T) {
	t.Parallel()

	known := []string{
		"location_patch_example_location.json",
		"location_patch_example_remove_evse.json",
		"location_patch_example_status.json",
		"location_patch_example_tariff.json",
		"token_patch_example.json",
		"transport_and_format_version_details_example.json",
		"transport_and_format_version_info_example.json",
		"version_details_example.json",
		"version_details_example2.json",
		"versions_info_example.json",
	}

	for _, example := range examples() {
		known = append(known, example.file+".json")
	}

	known = slices.AppendSeq(known, maps.Keys(badExamples()))

	files, err := os.ReadDir(filepath.Join(specFolder, "examples"))
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		name := file.Name()
		if !strings.HasPrefix(name, "tariff") && !slices.Contains(known, name) {
			t.Errorf("no test reads %s", name)
		}
	}
}

// Every constructor accepts an object with every field of its class, and each
// accessor returns its field. The name of the file is the name of the class.
// The spec has no such example for these classes.
func TestCompleteObjects_AreAccepted(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	files, err := filepath.Glob(
		filepath.Join("testdata", "complete", "*.json"),
	)
	if err != nil || len(files) == noLength {
		t.Fatalf("got %d files: %v", len(files), err)
	}

	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")

		text, err := os.ReadFile(file) //nolint:gosec // A file of testdata.
		if err != nil {
			t.Fatal(err)
		}

		err = all.readJSON(name, text, "")
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}

		var object map[string]any

		err = json.Unmarshal(text, &object)
		if err != nil {
			t.Fatal(err)
		}

		count := all.fields(all.classes()[name]).NumField()
		if len(object) != count {
			t.Errorf("%s: got %d fields, want %d", name, len(object), count)
		}
	}
}

// The reader of the tests finds what a constructor cannot see.
func TestExamples_ReaderReportsErrors(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	for text, want := range map[string]error{
		`{}`:                                 errMissing,
		`{"language": "en"}`:                 errMissing,
		`{"language": "en", "txt": "a"}`:     errUnknown,
		`{"language": 1, "text": "a"}`:       errKind,
		`{"language": null, "text": "a"}`:    errKind,
		`{"language": "eng", "text": "abc"}`: ocpi230types.ErrInvalidValue,
	} {
		err := all.readJSON("DisplayText", []byte(text), "")
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", text, err, want)
		}
	}
}
