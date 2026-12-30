package solution

import (
	"bytes"
	"testing"
)

func TestExtractHeader_DoesNotRetainBackingArray(t *testing.T) {
	data := make([]byte, 1024)
	copy(data, []byte("HDR1-payload-data"))

	got := ExtractHeader(data, 4)

	want := []byte("HDR1")
	if !bytes.Equal(got, want) {
		t.Fatalf("ExtractHeader() = %q, want %q", got, want)
	}

	if cap(got) != len(want) {
		t.Fatalf("cap(ExtractHeader()) = %d, want %d (retains large backing array)", cap(got), len(want))
	}

	got[0] = 'X'
	if data[0] == 'X' {
		t.Fatalf("mutating header mutated original data backing array")
	}
}
