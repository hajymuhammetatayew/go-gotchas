package exercise

// ExtractHeader returns the first size bytes of data.
//
// BUG: Returning a direct sub-slice keeps the entire backing array of data
// alive in memory as long as the returned header is referenced.
//
// TODO: Fix ExtractHeader so that the returned slice does not retain data's
// backing array.
func ExtractHeader(data []byte, size int) []byte {
	return data[:size]
}
