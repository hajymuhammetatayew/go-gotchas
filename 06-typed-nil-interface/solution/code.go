package solution

// ValidationError is a custom error type returned when validation fails.
type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string {
	return e.Msg
}

// CheckPositive validates that `n` is greater than zero.
func CheckPositive(n int) error {
	if n <= 0 {
		return &ValidationError{Msg: "number must be positive"}
	}
	return nil
}
