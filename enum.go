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

	return "", refused(
		typeName, input, "the value must be one that the enum lists", section,
	)
}

// parseOpenEnum converts input to the OpenEnum T. The spec leaves "room for
// implementers to use other values", so the rules are those of a string.
//
//nolint:ireturn // T is a concrete enum type, not an interface.
func parseOpenEnum[T ~string](input, typeName, section string) (T, error) {
	if !isPrintableUTF8(input) {
		return "", refused(
			typeName, input, "only printable UTF-8 is allowed", section,
		)
	}

	return T(input), nil
}
