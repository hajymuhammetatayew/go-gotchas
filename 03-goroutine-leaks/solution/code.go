package solution

import "context"

// GenerateNumbers returns a channel that emits integers from 0 up to limit-1,
// exiting promptly if ctx is cancelled.
func GenerateNumbers(ctx context.Context, limit int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < limit; i++ {
			select {
			case ch <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}
