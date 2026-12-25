package ocpi230types

// closedEnum is an enum of the spec: a string type whose IsValid method
// reports whether the spec lists the value.
type closedEnum interface {
	~string
	IsValid() bool
}

// parseEnum converts input to the enum T. The match is exact: "All strings in
// messages and enumerations are case sensitive" (Types, string). typeName is
// the spec name of T, and section is the place that lists its values.
//
//nolint:ireturn // T is a concrete enum type, not an interface.
func parseEnum[T closedEnum](input, typeName, section string) (T, error) {
	value := T(input)
	if value.IsValid() {
		return value, nil
	}

	sentinel := ErrInvalidValue
	if input == "" {
		sentinel = ErrEmptyValue
	}

	return "", &ValidationError{
		Field:   "",
		Type:    typeName,
		Value:   input,
		Rule:    "the value must be one that the enum lists",
		Section: section,
		Err:     sentinel,
	}
}
