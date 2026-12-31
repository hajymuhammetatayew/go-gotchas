# 05 — Channel Deadlocks

## What Happens?

A **channel deadlock** happens when goroutines wait forever on channel send/receive operations that can never complete, because no other goroutine is available to send, receive, or close the channel.

In Go, when *all* goroutines are blocked like this, the runtime crashes the program with:

```text
fatal error: all goroutines are asleep - deadlock!
```

In real services, even a *partial* deadlock (where only some goroutines block forever) silently hangs requests and leaks memory without triggering a crash.

## Example

```go
func sum(nums []int) int {
	ch := make(chan int)

	go func() {
		for _, n := range nums {
			ch <- n
		}
		// BUG: forgot close(ch)!
	}()

	total := 0
	for n := range ch { // blocks forever waiting for ch to close
		total += n
	}
	return total
}
```

The sender finishes pushing all values and exits, but `range ch` keeps waiting for the next value or a `close(ch)` signal that never arrives.

## Common Causes of Channel Deadlocks

### 1. Sending to an Unbuffered Channel Without a Receiver
Writing `ch <- v` on an unbuffered channel in the same goroutine that later reads `<-ch` blocks immediately on the send.

### 2. Forgetting to `close(ch)` When Using `range`
A `for v := range ch` loop only terminates when `ch` is closed. If the sender exits without calling `close(ch)`, the receiver blocks forever.

### 3. Waiting on a Channel Nobody Sends To (or Full Buffered Channel)
If a goroutine returns early on an error without sending to a result channel or closing it, the caller blocks indefinitely. Similarly, sending more items than a buffered channel's capacity with no concurrent reader causes a deadlock.

### 4. Holding a Mutex Across a Channel Operation
Goroutine A holds `mu` and waits to receive from `ch`, while Goroutine B tries to lock `mu` before sending to `ch`. Neither can proceed.

## How to Fix It

1. **Close channels from the sender side** (often with `defer close(ch)`):
   ```go
   go func() {
   	defer close(ch)
   	for _, n := range nums {
   		ch <- n
   	}
   }()
   ```

2. **Use separate goroutines for sending and receiving** when working with unbuffered channels.

3. **Use `select` with `context.Context` or timeouts** so goroutines don't block forever if a peer exits early.

4. **Buffer channels only when the bound is known**, and never rely on buffering alone to hide a missing consumer.

## Exercise

Fix `Sum` in `exercise/code.go` so the receiver loop terminates properly and no deadlock occurs.

Run the exercise test (expected to fail initially):

```bash
go test -v ./05-channel-deadlocks/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./05-channel-deadlocks/solution
```
