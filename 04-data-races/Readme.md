# 04 — Data Races

## What Happens?

A **data race** happens when two or more goroutines access the same memory location concurrently, and **at least one of them is a write**, with no synchronization (such as a mutex, atomic operation, or channel).

In Go, data races are **undefined behavior**. A program may appear to work on your machine and then silently lose updates, corrupt data, or crash in production.

## Example

```go
func count(workers, increments int) int {
	total := 0
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				total++ // data race! read-modify-write is NOT atomic
			}
		}()
	}

	wg.Wait()
	return total
}
```

`total++` is actually three steps: read `total`, add `1`, write `total`. When two goroutines interleave those steps, one increment overwrites the other.

## Common Causes of Data Races

### 1. Unprotected Shared Counters & Struct Fields
Multiple goroutines incrementing a counter or mutating struct fields without a `sync.Mutex` or `sync/atomic`.

### 2. Concurrent Map Reads and Writes
Go's built-in `map` is **not safe for concurrent use**. Concurrent writes (or a read concurrent with a write) can cause a fatal runtime error (`fatal error: concurrent map writes`) that cannot even be recovered with `recover()`.

### 3. Sharing Slices Across Goroutines
Appending to the same slice concurrently or mutating overlapping backing arrays without synchronization causes lost elements or corrupted data.

### 4. Named Return Values or Shared Error Variables
Writing to a shared `err` variable from multiple goroutines instead of using a channel or `errgroup.Group`.

### 5. Detecting Races with `-race`
Go includes a built-in race detector. Always run it in tests and CI:

```bash
go test -race ./...
```

## How to Fix It

1. **Protect shared state with `sync.Mutex` (or `sync.RWMutex`)**:
   ```go
   mu.Lock()
   total++
   mu.Unlock()
   ```

2. **Use `sync/atomic` for simple counters and flags**:
   ```go
   var total atomic.Int64
   total.Add(1)
   ```

3. **Share memory by communicating (channels)**:
   Have each worker send its partial result over a channel and sum them in a single goroutine.

4. **Avoid shared mutable state altogether**:
   Compute local results per goroutine and combine them after `wg.Wait()`.

## Exercise

Fix `ConcurrentCount` in `exercise/code.go` so that concurrent increments are properly synchronized and no data race occurs.

Run the exercise test (expected to fail initially):

```bash
go test -race -v ./04-data-races/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -race -v ./04-data-races/solution
```
