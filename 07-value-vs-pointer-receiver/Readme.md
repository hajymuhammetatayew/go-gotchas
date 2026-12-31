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
Using `func (c ServerConfig) SetDefaultTimeout()` instead of `func (c *ServerConfig) SetDefaultTimeout()` modifies only a copy, so the caller's struct stays unchanged.

### 2. Interface Satisfaction Mismatch (`T` vs `*T`)
If a method like `String()` or `MarshalJSON()` uses a pointer receiver `*T`, a value `T` does **not** satisfy the interface:

```go
type Money struct{ Amount int }

func (m *Money) String() string { return fmt.Sprintf("$%d", m.Amount) }

m := Money{Amount: 100}
fmt.Println(m)  // prints {100} — String() is not called!
fmt.Println(&m) // prints $100
```

### 3. Copying `sync.Mutex` / `sync.WaitGroup`
If a struct contains a `sync.Mutex` and a method uses a value receiver, every call locks a copy of the mutex, breaking synchronization and causing data races:

```go
type Cache struct {
	mu   sync.Mutex
	data map[string]string
}

func (c Cache) Get(key string) string { // BUG: copies mu!
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data[key]
}
```

### 4. Calling Pointer Methods on Non-Addressable Values
Map elements are not addressable, so calling a pointer-receiver method directly on `users["1"]` fails to compile:

```go
users := map[string]User{"1": {Name: "Ali"}}
users["1"].Rename("Weli") // compile error: cannot call pointer method
```

### 5. Calling a Pointer Method on a `nil` Pointer
A method with a pointer receiver can be called on a `nil` pointer (`var c *Counter; c.Inc()`), which panics as soon as it dereferences a field.

## How to Fix It

1. **Use a pointer receiver when the method mutates the receiver or the struct contains a `sync.Mutex` / `sync.WaitGroup`**:
   ```go
   func (c *Counter) Inc() {
   	c.Value++
   }
   ```

2. **Use a value receiver for small, immutable types** (like `time.Time`, `Point`, or read-only `String()` / `MarshalJSON()` methods).

3. **Be consistent**: if any method on a type needs a pointer receiver, prefer pointer receivers on the other methods of that type as well.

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
