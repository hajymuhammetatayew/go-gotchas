package solution

import (
	"slices"
	"testing"
)

func TestAddTag_DoesNotMutateBackingArray(t *testing.T) {
	original := []string{"go", "backend", "api", "v1"}
	prefix := original[:2] // len=2, cap=4

	got := AddTag(prefix, "security")

	wantGot := []string{"go", "backend", "security"}
	if !slices.Equal(got, wantGot) {
		t.Fatalf("AddTag() = %v, want %v", got, wantGot)
	}

	wantOriginal := []string{"go", "backend", "api", "v1"}
	if !slices.Equal(original, wantOriginal) {
		t.Fatalf("original slice mutated: got %v, want %v", original, wantOriginal)
	}
}
