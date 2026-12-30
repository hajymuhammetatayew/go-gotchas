package exercise

import "context"

// GenerateNumbers returns a channel that emits integers from 0 up to limit-1.
//
// BUG: It ignores ctx. If the caller stops reading early and cancels ctx,
// the goroutine blocks forever on `ch <- i` and leaks.
//
// TODO: Fix GenerateNumbers so the goroutine exits when ctx is cancelled.
func GenerateNumbers(ctx context.Context, limit int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < limit; i++ {
			ch <- i
		}
	}()
	return ch
}
