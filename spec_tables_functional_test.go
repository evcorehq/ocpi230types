//go:build !unit && !integration

package ocpi230types_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	// specFolder holds the unchanged copies of the spec chapters.
	specFolder = "testdata/spec"
	// tableMark opens and closes an AsciiDoc table.
	tableMark = "|==="
	// cellMark starts each cell of a table.
	cellMark = "|"
	// space separates the words of a heading and of a printed row.
	space = " "
	// noLength is the length of an empty list.
	noLength = 0
	// headingText is the group of specHeading that holds the text.
	headingText = 1
)

// The parts of a table.
const (
	headerRow = iota
	firstRow
)

// The columns of a class table that the tests read. The value of an enum is
// in the first column too.
const (
	columnName = iota
	columnType
	columnCard
	classColumns
)

var (
	// specHeading matches a section heading, for example
	// "==== TokenType _OpenEnum_".
	specHeading = regexp.MustCompile(`^={2,} (.+)$`)
	// specLink matches a cross-reference and keeps its text, for example
	// "<<types.asciidoc#types_url_type,URL>>".
	specLink = regexp.MustCompile(`<<[^,>]*,([^>]*)>>`)
	// specAnchor matches an anchor in front of a property name.
	specAnchor = regexp.MustCompile(`\[\[[^\]]*\]\]`)
	// specCellStyle matches the AsciiDoc style of the next cell, which
	// follows a value in some enum tables, for example "LEFT a|".
	specCellStyle = regexp.MustCompile(`\s+a$`)
	// specRow matches a row that was read whole, for example
	// "EnergyContract contract_id string(64) ?" or "TaxIncluded N/A".
	specRow = regexp.MustCompile(
		`^\w+ ([a-z_]+ [A-Za-z]+([(\[]\d+[)\]])? [1?*+]|[\w/.]+)$`,
	)
)

// specField is one row of a class table.
type specField struct {
	name        string
	typ         string
	cardinality string
}

// specClass is a class or an object of the spec, with its fields in order.
type specClass struct {
	name   string
	fields []specField
}

// specEnum is an enum or an OpenEnum of the spec, with its values in order.
type specEnum struct {
	name   string
	open   bool
	values []string
}

// specTables holds every class and enum of the copied chapters.
type specTables struct {
	classes []specClass
	enums   []specEnum
}

// rows returns every row of the tables as text: the class, the property, its
// type and its cardinality, or the enum and the value.
func (s *specTables) rows() []string {
	var rows []string

	for _, class := range s.classes {
		for _, field := range class.fields {
			rows = append(rows, strings.Join([]string{
				class.name, field.name, field.typ, field.cardinality,
			}, space))
		}
	}

	for _, enum := range s.enums {
		for _, value := range enum.values {
			rows = append(rows, enum.name+space+value)
		}
	}

	return rows
}

// names returns the name of every class and enum, sorted.
func (s *specTables) names() []string {
	names := make([]string, noLength, len(s.classes)+len(s.enums))

	for _, class := range s.classes {
		names = append(names, class.name)
	}

	for _, enum := range s.enums {
		names = append(names, enum.name)
	}

	slices.Sort(names)

	return names
}

// enumValues returns the values of every enum, sorted, each one once.
func (s *specTables) enumValues() []string {
	var values []string

	for _, enum := range s.enums {
		values = append(values, enum.values...)
	}

	slices.Sort(values)

	return slices.Compact(values)
}

// readSpecTables parses every chapter in specFolder.
func readSpecTables(t *testing.T) specTables {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(specFolder, "*.asciidoc"))
	if err != nil {
		t.Fatal(err)
	}

	var tables specTables

	for _, path := range paths {
		text, err := os.ReadFile(path) //nolint:gosec // A file of testdata.
		if err != nil {
			t.Fatal(err)
		}

		tables.addChapter(string(text))
	}

	return tables
}

// addChapter adds the classes and enums of one chapter.
func (s *specTables) addChapter(text string) {
	var (
		heading string
		rows    [][]string
		inTable bool
	)

	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)

		switch match := specHeading.FindStringSubmatch(line); {
		case line == tableMark && inTable:
			s.addTable(heading, rows)

			inTable = false
		case line == tableMark:
			//nolint:prealloc // The number of rows is not known yet.
			inTable, rows = true, nil
		case inTable && strings.HasPrefix(line, cellMark):
			rows = append(rows, specCells(line))
		case !inTable && match != nil:
			heading = match[headingText]
		default: // Text outside a table, or a continued description.
		}
	}
}

// addTable adds the table under heading, if it defines a class or an enum.
func (s *specTables) addTable(heading string, rows [][]string) {
	name, kind, _ := strings.Cut(strings.ReplaceAll(heading, "_", ""), space)

	switch header := strings.Join(rows[headerRow], space); {
	case strings.HasPrefix(header, "Property Type Card."):
		s.classes = append(s.classes, newSpecClass(name, rows[firstRow:]))
	case kind == "enum", kind == "OpenEnum":
		s.enums = append(s.enums, newSpecEnum(name, kind, rows[firstRow:]))
	default: // Another table, such as request parameters.
	}
}

// newSpecClass reads the rows of a class table, without its header. A line
// with fewer columns continues the description of the row above it.
func newSpecClass(name string, rows [][]string) specClass {
	class := specClass{name: name, fields: nil}

	for _, row := range rows {
		if len(row) >= classColumns {
			class.fields = append(class.fields, specField{
				name: row[columnName], typ: row[columnType],
				cardinality: row[columnCard],
			})
		}
	}

	return class
}

// newSpecEnum reads the rows of an enum table, without its header.
func newSpecEnum(name, kind string, rows [][]string) specEnum {
	enum := specEnum{name: name, open: kind == "OpenEnum", values: nil}

	for _, row := range rows {
		enum.values = append(enum.values, row[columnName])
	}

	return enum
}

// specCells splits a table line into its cells, without markup.
func specCells(line string) []string {
	line = specLink.ReplaceAllString(line, "$1")
	line = specAnchor.ReplaceAllString(line, "")
	cells := strings.Split(strings.TrimPrefix(line, cellMark), cellMark)

	for i, cell := range cells {
		cell = strings.TrimSpace(strings.ReplaceAll(cell, "`", ""))
		cells[i] = specCellStyle.ReplaceAllString(cell, "")
	}

	return cells
}

// checkCount reports a count that differs from the plan.
func checkCount(t *testing.T, what string, got, want int) {
	t.Helper()

	if got != want {
		t.Errorf("got %d %s, want %d", got, what, want)
	}
}

func TestSpecTables_FindsEveryClass(t *testing.T) {
	t.Parallel()

	const wantClasses, wantFields = 55, 323

	var fields int

	names := make(map[string]bool)

	for _, class := range readSpecTables(t).classes {
		names[class.name] = true
		fields += len(class.fields)
	}

	checkCount(t, "classes", len(names), wantClasses)
	checkCount(t, "fields", fields, wantFields)
}

func TestSpecTables_FindsEveryEnum(t *testing.T) {
	t.Parallel()

	const wantEnums, wantOpen, wantValues = 36, 11, 242

	var open, values int

	names := make(map[string]bool)

	for _, enum := range readSpecTables(t).enums {
		names[enum.name] = true
		values += len(enum.values)

		if enum.open {
			open++
		}
	}

	checkCount(t, "enums", len(names), wantEnums)
	checkCount(t, "OpenEnums", open, wantOpen)
	checkCount(t, "values", values, wantValues)
}

func TestSpecTables_ReadsEveryRow(t *testing.T) {
	t.Parallel()

	tables := readSpecTables(t)

	for _, row := range tables.rows() {
		if !specRow.MatchString(row) {
			t.Errorf("unreadable row %q", row)
		}
	}
}

// The markup of these rows differs from the usual one: an anchor, square
// brackets, a cell style and a slash.
func TestSpecTables_ReadsUnusualRows(t *testing.T) {
	t.Parallel()

	tables := readSpecTables(t)
	rows := tables.rows()

	for _, want := range []string{
		"Location parking_places Parking *",
		"EVSE accepted_service_providers String[50] *",
		"EVSEPosition LEFT",
		"TaxIncluded N/A",
	} {
		if !slices.Contains(rows, want) {
			t.Errorf("missing row %q", want)
		}
	}
}
