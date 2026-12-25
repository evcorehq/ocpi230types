package ocpi230types

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrEmptyValue is the sentinel error for an empty value where the spec
	// needs one, for example an empty [Role]. Use [errors.Is] to check for
	// it.
	ErrEmptyValue = errors.New("value cannot be empty")

	// ErrInvalidValue is the sentinel error for a value that is not empty
	// and breaks a rule of the OCPI 2.3.0 spec. The godoc of each
	// constructor lists the rules that it checks. Use [errors.Is] to check
	// for it.
	ErrInvalidValue = errors.New("invalid value")
)

// ValidationError describes one value that breaks a rule of the OCPI 2.3.0
// spec. Every constructor of this package returns its failures as
// *ValidationError values.
//
// A *ValidationError wraps [ErrEmptyValue] or [ErrInvalidValue], so
// [errors.Is] works. A constructor that checks many rules can return one
// error that joins several *ValidationError values: [errors.AsType] returns
// the first one, and [ValidationErrors] returns all of them.
//
// ValidationError is not an OCPI type: the spec defines no error type.
type ValidationError struct {
	// Field is the path to the field, in the spec spelling, from the class
	// that the constructor builds, for example "evses[0].status". It is
	// empty when the constructor builds one value and not a class.
	Field string
	// Type is the type of the value, as the spec writes it, for example
	// "Role" or "CiString(36)".
	Type string
	// Value is the refused value, exactly as received. It is empty when the
	// value is missing.
	//
	// Error does not print it. The value can identify a driver, such as the
	// uid of a Token, and many programs log err.Error().
	Value string
	// Rule is the rule that the value breaks.
	Rule string
	// Section is the chapter and the section of OCPI 2.3.0 Edition 2 that
	// state the rule, for example "Types, Role".
	Section string
	// Err is [ErrEmptyValue] or [ErrInvalidValue].
	Err error
}

// refused returns the error for a single value that breaks rule. It wraps
// [ErrEmptyValue] if value is empty.
func refused(typeName, value, rule, section string) error {
	sentinel := ErrInvalidValue
	if value == "" {
		sentinel = ErrEmptyValue
	}

	return &ValidationError{
		Field:   "",
		Type:    typeName,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     sentinel,
	}
}

// inField returns err with the path field in front of the path of each
// [*ValidationError], or nil if err is nil. It copies the errors, so err does
// not change.
func inField(field string, err error) error {
	found := ValidationErrors(err)
	errs := make([]error, len(found))

	for i, inner := range found {
		moved := *inner
		moved.Field = strings.TrimSuffix(field+"."+inner.Field, ".")
		errs[i] = &moved
	}

	return errors.Join(errs...)
}

// Error returns the error in the form
// "field: invalid value (N bytes): rule (Type; OCPI 2.3.0, Section)". It
// leaves out an empty field. It never prints the refused value, only its
// length in bytes.
func (e *ValidationError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field + ": ")
	}

	if errors.Is(e.Err, ErrEmptyValue) {
		text.WriteString(ErrEmptyValue.Error())
	} else {
		text.WriteString(ErrInvalidValue.Error())
		text.WriteString(" (" + strconv.Itoa(len(e.Value)) + " bytes)")
	}

	text.WriteString(": " + e.Rule)
	text.WriteString(" (" + e.Type + "; OCPI 2.3.0, " + e.Section + ")")

	return text.String()
}

// Unwrap returns Err, so that [errors.Is] finds [ErrEmptyValue] and
// [ErrInvalidValue].
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// ValidationErrors returns every [*ValidationError] in err, in order. It
// looks through errors joined with [errors.Join] and errors wrapped with
// fmt.Errorf. It returns nil if err holds no *ValidationError.
func ValidationErrors(err error) []*ValidationError {
	//nolint:errorlint // The type switch walks the tree one level at a time.
	switch wrapped := err.(type) {
	case *ValidationError:
		if wrapped == nil {
			return nil
		}

		return []*ValidationError{wrapped}
	case interface{ Unwrap() []error }:
		var found []*ValidationError

		for _, inner := range wrapped.Unwrap() {
			found = append(found, ValidationErrors(inner)...)
		}

		return found
	case interface{ Unwrap() error }:
		return ValidationErrors(wrapped.Unwrap())
	default:
		return nil
	}
}
