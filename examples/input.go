package main

import (
	"fmt"
	"math"
)

// Circle represents a circle with a given radius.
type Circle struct {
	Radius float64
}

// Area computes the area of the circle.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Greet returns a greeting for the given name.
func Greet(name string) string {
	return "Hello, " + name
}

const (
	DefaultRadius = 1.0
	PiApprox      = 3.14159
)

var (
	version = "1.0.0"
	debug   = false
)

func main() {
	c := Circle{Radius: DefaultRadius}
	fmt.Println("Area:", c.Area())
	fmt.Println(Greet("world"))
	fmt.Println("version:", version)
	if debug {
		fmt.Println("debug mode on")
	}
	_ = math.Sqrt
}
