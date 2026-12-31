# 06 — Typed-nil Interface != nil

## What Happens?

In Go, an interface value is internally a pair: **`(type, value)`**.

An interface value is equal to `nil` **only when both its dynamic type and its dynamic value are `nil`**: `(nil, nil)`.

If you assign a `nil` pointer of a concrete type (e.g. `var err *MyError = nil`) to an interface (e.g. `error`), the interface holds **`(*MyError, nil)`**. Because the type is not `nil`, checking `err == nil` evaluates to **`false`**.

## Example

```go
type MyError struct {
	Msg string
}

func (e *MyError) Error() string {
	return e.Msg
}

func validate(ok bool) error {
	var err *MyError
	if !ok {
		err = &MyError{Msg: "invalid input"}
	}
	return err // BUG: when ok is true, returns (*MyError, nil) != nil!
}
```

A caller checking `if err := validate(true); err != nil` unexpectedly enters the error branch even though no error occurred.

## Common Causes

### 1. Returning a Concrete Error Pointer Variable
Declaring `var err *CustomError` and returning `err` from a function whose return type is `error`.

### 2. Returning Other Concrete Nil Pointers as Interfaces
The same trap applies to `io.Reader`, `fmt.Stringer`, `any`, or any custom interface.

### 3. Passing a Typed Nil Pointer into a Helper Accepting an Interface
A function checking `if r == nil` will not treat `(*bytes.Buffer)(nil)` as `nil`.

## How to Fix It

1. **Explicitly return `nil` when there is no error**:
   ```go
   func validate(ok bool) error {
   	if !ok {
   		return &MyError{Msg: "invalid input"}
   	}
   	return nil
   }
   ```

2. **Declare the variable as the interface type (`var err error`)**, not the concrete pointer type (`var err *MyError`).

## Exercise

Fix `CheckPositive` in `exercise/code.go` so that it returns a true `nil` error interface when `n > 0`.

Run the exercise test (expected to fail initially):

```bash
go test -v ./06-typed-nil-interface/exercise
```

## Solution

A reference solution is available in `solution/code.go`.

Verify the solution:

```bash
go test -v ./06-typed-nil-interface/solution
```
