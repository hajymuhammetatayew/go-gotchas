package solution

// AddTag returns a new slice containing all elements of tags plus newTag
// without mutating the caller's backing array.
func AddTag(tags []string, newTag string) []string {
	// Full slice expression caps capacity to len, forcing append to allocate
	// a new backing array instead of overwriting adjacent elements.
	return append(tags[:len(tags):len(tags)], newTag)
}
