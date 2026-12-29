# 01 — Append Aliasing

## What Happens?

In Go, a slice is a small header with three fields:

- `ptr` — pointer to the backing array
- `len` — current number of elements
- `cap` — maximum capacity before reallocation

When you create a sub-slice (`s[:2]`, `s[1:3]`, etc.), the new slice **shares the same backing array**. If `len < cap`, `append()` does not allocate new memory — it writes directly into the next slot of the backing array, silently overwriting elements visible to other slices.

## Example

```go
base := []int{1, 2, 3, 4}
a := base[:2] // len=2, cap=4 (shares backing array with base)

b := append(a, 99) // spare capacity exists, no new array is allocated!

fmt.Println("base:", base) // [1 2 99 4] — base was mutated!
fmt.Println("b:   ", b)    // [1 2 99]
```

## All Common Problems Caused by Append Aliasing

### 1. Silent Data Corruption of the Original Slice
Appending to a sub-slice silently overwrites the next element in the original slice.

```go
orig := []int{1, 2, 3, 4}
sub := orig[:2]      // len=2, cap=4
_ = append(sub, 999) // orig == [1 2 999 4]
```

### 2. Two Apparently Independent Slices Corrupting Each Other
When two slices `a` and `b` are derived from the same `base` slice, the second `append` overwrites the first.

```go
base := make([]string, 1, 4)
base[0] = "root"

a := append(base, "user")
b := append(base, "admin")
// a == ["root" "admin"] (expected: ["root" "user"])
```

### 3. Corrupted Paths in Recursion / DFS / Backtracking
```go
results = append(results, append(path, node))
```
Later recursive calls append to the same backing array, mutating previously stored slices in `results`.

### 4. Data Races in Concurrency (Most Dangerous)
If multiple goroutines append to the same shared `base` slice with spare capacity, they write to the same index of the backing array concurrently.

```go
base := make([]int, 1, 10)
go func() { _ = append(base, 1) }() // RACE!
go func() { _ = append(base, 2) }() // RACE!
```

### 5. Cache / Shared State / Global Config Pollution
Returning a sub-slice from a cache or shared config (e.g., `GetRoles()`, `GetHeaders()`) lets callers accidentally mutate shared state by calling `append`.

### 6. Heisenbugs (Works Sometimes, Breaks Sometimes)
- When `len == cap`, `append` allocates a new array → **no bug.**
- When `len < cap`, `append` reuses the backing array → **bug.**

The same function can appear correct until a caller passes a slice with spare capacity.

### 7. Memory Leaks (The Flip Side)
A tiny sub-slice (`big[:2]`) keeps the entire large backing array alive in memory until it is copied into a new array.

### 8. Broken Batch / Pagination Boundaries
```go
all := []int{1, 2, 3, 4}
batch1 := all[0:2]          // [1 2], cap=4
batch1 = append(batch1, 99) // all[2] = 99
// next batch2 := all[2:4] -> [99 4] (expected: [3 4])
```

## How to Fix It

1. **Full slice expression** — limit `cap` to `len`:
   ```go
   b := append(a[:len(a):len(a)], 99)
   ```
   Now `len == cap`, so `append` is forced to allocate a new backing array.

2. **`slices.Clone`** (Go 1.21+):
   ```go
   b := append(slices.Clone(a), 99)
   ```

3. **`make` + `copy`**:
   ```go
   b := make([]int, len(a), len(a)+1)
   copy(b, a)
   b = append(b, 99)
   ```

## Exercise

Fix `AddTag` in `exercise/code.go` so that appending a new tag never mutates the caller's backing array.

Run the exercise test (expected to fail initially):

```bash
go test -v ./01-append-aliasing/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./01-append-aliasing/solution
```
