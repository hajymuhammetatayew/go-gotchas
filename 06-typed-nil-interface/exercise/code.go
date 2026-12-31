package exercise

// ValidationError is a custom error type returned when validation fails.
type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string {
	return e.Msg
}

// CheckPositive validates that `n` is greater than zero.
//
// BUG: Returning a nil *ValidationError wrapped in an error interface yields
// a typed-nil interface (*ValidationError, nil), which is NOT equal to nil.
//
// TODO: Fix CheckPositive so it returns a true nil error when n > 0.
func CheckPositive(n int) error {
	var err *ValidationError
	if n <= 0 {
		err = &ValidationError{Msg: "number must be positive"}
	}
	return err
}
