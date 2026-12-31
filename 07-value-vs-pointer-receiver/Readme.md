# 07 — Value vs Pointer Receiver

## What Happens?

In Go, methods can be defined with either a **value receiver** (`func (c Counter) Inc()`) or a **pointer receiver** (`func (c *Counter) Inc()`).

- A **value receiver** receives a **copy** of the struct. Any mutation made to its fields modifies only the copy and is discarded when the method returns.
- A **pointer receiver** receives a **pointer** to the original struct. Mutations modify the caller's value directly.

## Example

```go
type Counter struct {
	Value int
}

func (c Counter) Inc() {
	c.Value++ // BUG: modifies a copy of Counter!
}

func main() {
	c := Counter{}
	c.Inc()
	// c.Value is still 0, not 1!
}
```

## Common Causes

### 1. Mutating State on a Value Receiver
Using `func (s MyStruct) Set(...)` instead of `func (s *MyStruct) Set(...)` when a method needs to update fields.

### 2. Mixing Value and Pointer Receivers
If some methods use a pointer receiver (e.g. to mutate state) and others use a value receiver, the type's method set can be surprising when satisfying interfaces:
- A value `T` only has methods with value receivers `(t T)`.
- A pointer `*T` has both value and pointer receiver methods.

### 3. Copying Large Structs
Even when a method does not mutate state, passing a large struct by value copies the entire struct on every call.

## How to Fix It

1. **Use a pointer receiver when the method mutates the receiver**:
   ```go
   func (c *Counter) Inc() {
   	c.Value++
   }
   ```

2. **Be consistent**: if any method on a type needs a pointer receiver, prefer pointer receivers on the other methods of that type as well.

## Exercise

Fix `Counter.Inc` in `exercise/code.go` so that calling `c.Inc()` increments the original `Counter`'s `Value`.

Run the exercise test (expected to fail initially):

```bash
go test -v ./07-value-vs-pointer-receiver/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./07-value-vs-pointer-receiver/solution
```
