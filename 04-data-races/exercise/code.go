package exercise

import "sync"

// ConcurrentCount spawns `workers` goroutines, each incrementing a shared
// counter `increments` times, and returns the final total.
//
// BUG: Multiple goroutines read and write `total` concurrently without
// synchronization, causing a data race and lost updates.
//
// TODO: Fix ConcurrentCount so there is no data race and it returns
// workers * increments.
func ConcurrentCount(workers, increments int) int {
	total := 0
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				total++
			}
		}()
	}

	wg.Wait()
	return total
}
