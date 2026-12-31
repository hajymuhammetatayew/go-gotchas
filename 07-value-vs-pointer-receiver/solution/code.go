package solution

// Counter keeps track of an integer count.
type Counter struct {
	Value int
}

// Inc increments the counter by 1.
func (c *Counter) Inc() {
	c.Value++
}
