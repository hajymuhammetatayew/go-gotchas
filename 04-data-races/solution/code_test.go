package solution

import "testing"

func TestConcurrentCount_NoDataRace(t *testing.T) {
	const workers = 10
	const increments = 1000
	want := workers * increments

	if got := ConcurrentCount(workers, increments); got != want {
		t.Fatalf("ConcurrentCount(%d, %d) = %d, want %d", workers, increments, got, want)
	}
}
