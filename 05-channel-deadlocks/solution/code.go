package solution

// Sum sends all numbers from `nums` over a channel in a separate goroutine,
// receives them with `range`, and returns their total without deadlocking.
func Sum(nums []int) int {
	ch := make(chan int)

	go func() {
		defer close(ch)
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
