package exercise

import "testing"

func TestCheckPositive_ReturnsNilWhenValid(t *testing.T) {
	if err := CheckPositive(10); err != nil {
		t.Fatalf("CheckPositive(10) = %T(%v), want nil", err, err)
	}
}

func TestCheckPositive_ReturnsErrorWhenInvalid(t *testing.T) {
	if err := CheckPositive(-1); err == nil {
		t.Fatal("CheckPositive(-1) = nil, want non-nil error")
	}
}
