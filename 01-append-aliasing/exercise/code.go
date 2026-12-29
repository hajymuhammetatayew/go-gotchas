package exercise

// AddTag returns a new slice containing all elements of tags plus newTag.
//
// BUG: When tags shares a backing array with another slice and has spare
// capacity, append mutates the shared backing array.
//
// TODO: Fix AddTag so that it never mutates the caller's backing array.
func AddTag(tags []string, newTag string) []string {
	return append(tags, newTag)
}
