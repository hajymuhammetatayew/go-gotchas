package solution

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestGenerateNumbers_NoGoroutineLeakOnCancel(t *testing.T) {
	before := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	ch := GenerateNumbers(ctx, 1_000_000)

	// Read only the first value, then cancel.
	if got := <-ch; got != 0 {
		t.Fatalf("first value = %d, want 0", got)
	}
	cancel()

	// Give the goroutine a moment to exit.
	deadline := time.Now().Add(200 * time.Millisecond)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leaked: before=%d, after=%d", before, after)
	}
}
