# 03 — Goroutine Leaks

## What Happens?

A **goroutine leak** happens when a goroutine is started and never exits — usually because it is blocked forever waiting on a channel send, channel receive, mutex, or I/O operation that will never complete.

Go's garbage collector **cannot collect** a blocked goroutine or the memory it references. Over time, leaked goroutines accumulate until the process runs out of memory or slows to a crawl.

## Example

```go
func firstResult(ctx context.Context) (string, error) {
	ch := make(chan string) // unbuffered!
	go func() {
		ch <- doSlowWork() // blocks forever if ctx cancels first!
	}()

	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		return "", ctx.Err() // nobody will ever read from ch
	}
}
```

## All Common Problems Caused by Goroutine Leaks

### 1. Slow Memory Exhaustion & OOM Kills
Each goroutine starts with a small stack (~2 KB) plus whatever heap objects it references. Thousands or millions of leaked goroutines steadily consume RAM until the container is **OOMKilled**.

### 2. Blocked Channel Sends on Early Return / Timeout
When a caller returns early on `ctx.Done()` or a timeout, a worker trying to send its result on an unbuffered (or full buffered) channel blocks forever.

```go
ch := make(chan int)
go func() { ch <- compute() }()
return // goroutine leaks forever
```

### 3. Blocked Channel Receives (Forgotten `close`)
A worker ranging over a channel (`for job := range jobs`) never exits if the producer forgets to `close(jobs)` or panics before closing it.

### 4. Missing Context Cancellation in Loops / Generators
Background generators, pollers, or workers that loop without checking `<-ctx.Done()` keep running long after the HTTP request, job, or test that spawned them has finished.

### 5. HTTP / Network Requests Without Timeouts
Using `http.Get(url)` (the default client has no timeout) or a DB query without a context deadline lets goroutines hang indefinitely when a downstream service stalls.

### 6. Unstopped `time.Ticker` / Long-Lived Timers
Forgetting `defer ticker.Stop()` in a loop or goroutine keeps timers alive in the runtime and prevents related goroutines from exiting cleanly.

### 7. Deadlocks / Stuck Mutexes
A goroutine waiting on a `sync.Mutex`, `sync.WaitGroup`, or `sync.Cond` that is never released/done stays parked for the lifetime of the process.

### 8. Leaked Goroutines in Production Causing CPU & Scheduler Overhead
Even parked goroutines retain references in memory, inflate stack traces during debugging/crashes, and can make graceful shutdowns hang.

## How to Fix It

1. **Always respect `context.Context` cancellation**:
   ```go
   select {
   case ch <- val:
   case <-ctx.Done():
       return
   }
   ```

2. **Use a buffered channel** when sending a single result:
   ```go
   ch := make(chan string, 1) // send won't block even if caller timed out
   ```

3. **Close channels when the producer finishes**:
   ```go
   defer close(ch)
   ```

4. **Always set timeouts** on HTTP/DB/RPC calls and always call `defer ticker.Stop()`.

5. **Use `runtime.NumGoroutine()` or `goleak`** in tests to catch leaks early.

## Exercise

Fix `GenerateNumbers` in `exercise/code.go` so that the spawned goroutine exits promptly when `ctx` is cancelled instead of blocking forever on `ch <- i`.

Run the exercise test (expected to fail initially):

```bash
go test -v ./03-goroutine-leaks/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./03-goroutine-leaks/solution
```
