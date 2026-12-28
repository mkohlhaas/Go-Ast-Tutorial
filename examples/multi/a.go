package multipkg

import "fmt"

// Person is a person with a name.
type Person struct {
	Name string
}

// SayHello prints a greeting using the person's name.
func (p Person) SayHello() {
	fmt.Println("Hello,", p.Name)
}

// Add returns the sum of two integers.
func Add(a, b int) int {
	return a + b
}
