# 08 — Defer in Loops

## What Happens?

In Go, `defer` is scoped to the **enclosing function**, not to a `for` loop iteration or block.

When you call `defer` inside a loop, the deferred calls are pushed onto the function's defer stack and **do not run until the entire function returns**. If a loop opens many resources (files, HTTP response bodies, database rows, mutexes), they all stay open at the same time — causing resource exhaustion, file descriptor leaks, or deadlocks.

## Example

```go
func processFiles(paths []string) error {
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close() // BUG: stays open until processFiles returns!

		// ... read f ...
	}
	return nil
}
```

If `paths` has 10,000 entries, all 10,000 files remain open until `processFiles` returns.

## Common Causes

### 1. Closing Files or Connections in a Loop
Using `defer f.Close()` or `defer resp.Body.Close()` inside a loop keeps every file descriptor or TCP connection alive until the loop finishes and the outer function exits.

### 2. Unlocking a Mutex in a Loop
```go
for _, k := range keys {
	mu.Lock()
	defer mu.Unlock() // BUG: deadlocks on the second iteration!
	process(k)
}
```

### 3. Canceling `context.WithTimeout` in a Loop
```go
for _, url := range urls {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel() // BUG: timers and context state stay live until return!
	fetch(ctx, url)
}
```

## How to Fix It

1. **Extract the loop body into a helper function** so `defer` runs at the end of each iteration:
   ```go
   func processFiles(paths []string) error {
   	for _, path := range paths {
   		if err := processOne(path); err != nil {
   			return err
   		}
   	}
   	return nil
   }

   func processOne(path string) error {
   	f, err := os.Open(path)
   	if err != nil {
   		return err
   	}
   	defer f.Close()

   	// ... read f ...
   	return nil
   }
   ```

2. **Wrap the iteration body in an anonymous function**:
   ```go
   for _, path := range paths {
   	if err := func() error {
   		f, err := os.Open(path)
   		if err != nil {
   			return err
   		}
   		defer f.Close()
   		// ... read f ...
   		return nil
   	}(); err != nil {
   		return err
   	}
   }
   ```

3. **Close explicitly** (when there is no early return or panic risk inside the iteration).

## Exercise

Fix `ProcessAll` in `exercise/code.go` so that each `io.Closer` is closed at the end of its own loop iteration instead of waiting until `ProcessAll` returns.

Run the exercise test (expected to fail initially):

```bash
go test -v ./08-defer-in-loops/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./08-defer-in-loops/solution
```
