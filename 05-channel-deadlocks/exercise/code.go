package exercise

// Sum sends all numbers from `nums` over a channel in a separate goroutine,
// receives them with `range`, and returns their total.
//
// BUG: The sender goroutine never closes `ch`, so `for n := range ch` blocks
// forever waiting for more values (deadlock).
//
// TODO: Fix Sum so the channel is closed when sending is complete and Sum
// returns the correct total without deadlocking.
func Sum(nums []int) int {
	ch := make(chan int)

	go func() {
		for _, n := range nums {
			ch <- n
		}
	}()

	total := 0
	for n := range ch {
		total += n
	}
	return total
}
