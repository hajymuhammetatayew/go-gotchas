package exercise

import "testing"

func TestCounter_Inc(t *testing.T) {
	c := Counter{}
	c.Inc()
	c.Inc()

	if c.Value != 2 {
		t.Fatalf("c.Value = %d, want 2", c.Value)
	}
}
