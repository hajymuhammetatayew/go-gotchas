package exercise

import (
	"testing"
	"time"
)

func TestSum_NoDeadlock(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	want := 15

	done := make(chan int, 1)
	go func() {
		done <- Sum(nums)
	}()

	select {
	case got := <-done:
		if got != want {
			t.Fatalf("Sum(%v) = %d, want %d", nums, got, want)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatalf("Sum(%v) deadlocked (timed out waiting for return)", nums)
	}
}
