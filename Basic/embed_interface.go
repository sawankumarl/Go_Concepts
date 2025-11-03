package main

/*
import (
	"fmt"
	"math"
)

// Defining an interface named 'shape'
type shape interface {
	area() float64
}

// Defining an interface named 'object'
type object interface {
	volume() float64
}

// geometry is embedding shape and object interfaces
type geometry interface {
	shape
	object
	getColor() string
}

// Defining a struct named 'cube'
type cube struct {
	edge  float64
	color string
}

// Implementing the 'area' method for the 'cube' struct
func (c cube) area() float64 {
	return 6 * (c.edge * c.edge)
}

// Implementing the 'volume' method for the 'cube' struct
func (c cube) volume() float64 {
	return math.Pow(c.edge, 3)
}

func (c cube) getColor() string {
	return c.color
}

// Function to measure the area and volume of a geometry
func measure(g geometry) (float64, float64) {
	a := g.area()
	v := g.volume()
	return a, v
}

func main() {
	c := cube{edge: 2}
	a, v := measure(c)
	fmt.Printf("Area: %v, Volume: %v\n", a, v)
}
*/
