package multipkg

// Subtract returns the difference of two integers.
func Subtract(a, b int) int {
	return a - b
}

// Counter is a simple counter type.
type Counter int

// Inc increments the counter by one.
func (c *Counter) Inc() {
	*c++
}

// helper is an unexported helper with no callers.
func helper() int {
	return 1
}
