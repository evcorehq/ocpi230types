package ocpi230types

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// copyPointer returns a pointer to a copy of *value, or nil if value is nil. A
// class uses it for each optional field, so that it never shares memory with
// its caller.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}

// copyList returns a copy of list, or nil if list is empty. So an empty list
// and an absent list are the same value.
func copyList[T any](list []T) []T {
	if len(list) == noItems {
		return nil
	}

	return slices.Clone(list)
}

// classText builds the text that the String method of a class returns: the
// name of the class, then each field that is set, in the order of the spec,
// for example "DisplayText{language: en, text: Free parking}".
type classText struct {
	text      strings.Builder
	separator string
}

// newClassText starts the text of a value of the class name.
func newClassText(name string) *classText {
	text := &classText{text: strings.Builder{}, separator: ""}
	text.text.WriteString(name + "{")

	return text
}

// String ends the text and returns it.
func (c *classText) String() string { return c.text.String() + "}" }

// add writes a field with its value.
func (c *classText) add(field string, value fmt.Stringer) {
	c.addText(field, value.String())
}

// addList writes a list field by its length, for example "taxes: [2 items]".
// It writes nothing for an empty list.
func (c *classText) addList(field string, length int) {
	if length != noItems {
		c.addText(field, "["+strconv.Itoa(length)+" items]")
	}
}

// addBool writes a boolean field.
func (c *classText) addBool(field string, value bool) {
	c.addText(field, strconv.FormatBool(value))
}

// addOptionalBool writes a boolean field if value is not nil.
func (c *classText) addOptionalBool(field string, value *bool) {
	if value != nil {
		c.addBool(field, *value)
	}
}

// addInt writes a number field.
func (c *classText) addInt(field string, value int) {
	c.addText(field, strconv.Itoa(value))
}

// addOptionalInt writes a number field if value is not nil.
func (c *classText) addOptionalInt(field string, value *int) {
	if value != nil {
		c.addText(field, strconv.Itoa(*value))
	}
}

// addText writes a field with the text of its value.
func (c *classText) addText(field, value string) {
	c.text.WriteString(c.separator + field + ": " + value)
	c.separator = ", "
}

// addOptional writes the field if value is not nil.
func addOptional[T fmt.Stringer](text *classText, field string, value *T) {
	if value != nil {
		text.add(field, *value)
	}
}
