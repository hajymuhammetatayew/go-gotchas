package solution

// ExtractHeader returns a new slice containing the first size bytes of data
// without retaining data's backing array.
func ExtractHeader(data []byte, size int) []byte {
	header := make([]byte, size)
	copy(header, data[:size])
	return header
}
