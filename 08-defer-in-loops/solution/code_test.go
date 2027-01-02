package solution

import (
	"io"
	"testing"
)

type fakeResource struct {
	onClose func()
}

func (f *fakeResource) Close() error {
	f.onClose()
	return nil
}

func TestProcessAll_ClosesEachIteration(t *testing.T) {
	names := []string{"a", "b", "c", "d"}
	openCount := 0
	maxOpen := 0
	closedCount := 0

	open := func(name string) (io.Closer, error) {
		openCount++
		if openCount > maxOpen {
			maxOpen = openCount
		}
		return &fakeResource{
			onClose: func() {
				openCount--
				closedCount++
			},
		}, nil
	}

	err := ProcessAll(names, open, func(io.Closer) error { return nil })
	if err != nil {
		t.Fatalf("ProcessAll returned unexpected error: %v", err)
	}
	if maxOpen != 1 {
		t.Fatalf("maxOpen = %d, want 1 (resources were not closed at the end of each iteration)", maxOpen)
	}
	if closedCount != len(names) {
		t.Fatalf("closedCount = %d, want %d", closedCount, len(names))
	}
}
