package main

/*
import "fmt"

type coffee interface {
	cost() int
	desc() string
}

type SimpleCofee struct{}

func (s *SimpleCofee) cost() int {
	return 2.0
}

func (s *SimpleCofee) desc() string {
	return "Simple Coffee desc "
}

type milk struct {
	coffee coffee
}

func (m *milk) cost() int {
	return m.coffee.cost() + 5.0
}

func (m *milk) desc() string {
	return m.coffee.desc() + ", Milk"
}

type caromel struct {
	coffee coffee
}

func (c *caromel) cost() int {
	return c.coffee.cost() + 10.0
}

func (c *caromel) desc() string {
	return c.coffee.desc() + ", Caromel"
}

func main() {
	fmt.Println("Decorator Pattern")
	coffee := &SimpleCofee{}
	coffeewithMilk := &milk{coffee: coffee}
	fmt.Println(coffeewithMilk.cost(), coffeewithMilk.coffee.desc())

	coffeewithcaromel := &caromel{coffee: coffee}
	fmt.Println(coffeewithcaromel.cost(), coffeewithMilk.coffee.desc())

	coffeewithmilkandcaromel := &milk{coffee: &caromel{coffee: coffee}}
	fmt.Println(coffeewithmilkandcaromel.cost(), coffeewithmilkandcaromel.desc())
}
*/
