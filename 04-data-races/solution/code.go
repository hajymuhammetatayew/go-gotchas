package solution

import "sync"

// ConcurrentCount spawns `workers` goroutines, each incrementing a shared
// counter `increments` times, and returns the final total without data races.
func ConcurrentCount(workers, increments int) int {
	total := 0
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				mu.Lock()
				total++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return total
}
