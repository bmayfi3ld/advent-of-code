package to

// takes anything and returns a pointer for it
func Ptr[T any](in T) *T {
	return &in
}
