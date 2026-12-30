# 02 — Sub-slice Memory Leak

## What Happens?

When you take a small sub-slice from a large slice (`big[:10]`), the new slice still points to the **entire original backing array**.

As long as that tiny sub-slice is reachable, Go's garbage collector **cannot free** the large backing array — even if you drop the original variable `big`.

## Example

```go
func getHeader(data []byte) []byte {
	return data[:16] // keeps the entire 10 MB backing array alive!
}

huge := make([]byte, 10<<20) // 10 MB
header := getHeader(huge)    // len=16, cap=10485760
huge = nil                   // does NOT free the 10 MB array!
_ = header
```

## All Common Problems Caused by Sub-slice Memory Leaks

### 1. OOM Kills from Large HTTP / File Buffers
Reading a 10 MB upload, log file, or HTTP response into a `[]byte` and returning just a small header, token, or line keeps the entire 10 MB buffer pinned in RAM. Under traffic, this quickly triggers container **OOMKill** events.

```go
func parseToken(body []byte) []byte {
	return body[:32] // retains the entire request body in memory
}
```

### 2. Long-Lived Caches, Maps, and In-Memory Indexes
Storing small sub-slices inside a global cache, map, or struct pins the original backing array for the entire lifetime of that entry — even after the request finishes.

```go
cache[id] = hugePayload[:16] // hugePayload stays alive until cache[id] is evicted
```

### 3. Shrinking a Slice of Pointers Without Zeroing
In job queues, pools, or caches storing `[]*User` or structs containing pointers/strings/slices, trimming with `s = s[:n]` does **not** clear references past index `n`. The GC cannot collect those objects until the slots are overwritten or zeroed.

```go
queue = queue[1:] // queue[0] is still referenced by the backing array!
```

### 4. `strings.Clone` / Substring Retention (Same Concept for Strings)
In Go, slicing a large `string` (`s[:10]`) shares the underlying byte buffer just like slices. Holding a small substring from a huge parsed JSON/XML/log string keeps the whole original string alive.

```go
small := hugeLogLine[:24] // retains the entire hugeLogLine
```

### 5. `regexp.Find` / `bytes.Split` / `strings.Split` in Parsers
Functions like `regexp.Find(data)`, `bytes.Split(buf, sep)`, or `bytes.TrimSpace(buf)` return sub-slices pointing into the original `buf`. Keeping even one match or token keeps the entire input buffer alive.

### 6. Event Loops, Channels, and Async Workers
Sending a small sub-slice over a channel to a background worker or logger extends the lifetime of the huge backing array until the worker finishes processing — often causing memory spikes under backpressure.

### 7. `sync.Pool` / Reusable Buffer Retention
If a handler slices into a buffer taken from `sync.Pool` and stores that sub-slice elsewhere, not only is memory retained, the caller may later see **corrupted data** when the pool reuses the buffer for another request.

### 8. Silent Data Corruption via Aliasing (The Flip Side)
Because the sub-slice still shares the backing array, a later `append` or write to it can mutate the original buffer (and vice versa). See [01 — Append Aliasing](../01-append-aliasing/Readme.md).

## How to Fix It

1. **`make` + `copy`**:
   ```go
   header := make([]byte, size)
   copy(header, data[:size])
   return header
   ```

2. **`slices.Clone`** (Go 1.21+):
   ```go
   return slices.Clone(data[:size])
   ```

3. **`strings.Clone`** (Go 1.20+) for substrings:
   ```go
   small := strings.Clone(hugeLogLine[:24])
   ```

4. **Zeroing dropped pointer elements** when trimming a slice in place:
   ```go
   clear(s[n:]) // Go 1.21+
   s = s[:n]
   ```

## Exercise

Fix `ExtractHeader` in `exercise/code.go` so that it returns a copy of the first `size` bytes without retaining `data`'s backing array.

Run the exercise test (expected to fail initially):

```bash
go test -v ./02-sub-slice-memory-leak/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./02-sub-slice-memory-leak/solution
```
