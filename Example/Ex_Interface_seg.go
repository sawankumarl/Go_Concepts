package main

import "fmt"

// Define interfaces
type worker interface {
	workerM()
}

type eat interface {
	eatM()
}

type sleep interface {
	sleepM()
}

// Define types
type Human struct{}
type Robot struct{}

// Implement methods for Human
func (h *Human) workerM() {
	fmt.Println("Human worker func call")
}

func (h *Human) eatM() {
	fmt.Println("Human eat func call")
}

func (h *Human) sleepM() {
	fmt.Println("Human sleep func call")
}

// Implement method for Robot
func (r *Robot) workerM() {
	fmt.Println("Robot worker func call")
}

func main() {
	// Create instances
	var robj worker = &Robot{}
	var hobj worker = &Human{}
	var heobj eat = &Human{}
	var hsobj sleep = &Human{}

	// Call interface methods
	robj.workerM()
	hobj.workerM()
	heobj.eatM()
	hsobj.sleepM()
}
