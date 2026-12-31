package exercise

// Counter keeps track of an integer count.
type Counter struct {
	Value int
}

// Inc increments the counter by 1.
//
// BUG: Inc uses a value receiver (c Counter), so it mutates a copy of Counter
// instead of the original value.
//
// TODO: Fix Inc so that calling c.Inc() increments c.Value.
func (c Counter) Inc() {
	c.Value++
}
