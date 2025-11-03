package main

/*
import (
	"fmt"
)

type set struct {
	data map[int]struct{}
}

func GetHashSet() set {
	return set{
		data: make(map[int]struct{}),
	}
}

func (s *set) add(val int) {
	if _, exists := s.data[val]; exists {
		fmt.Print("Not allowed")
		return
	}
	s.data[val] = struct{}{}
}
func (s *set) remove(val int) {
	delete(s.data, val)
}

func (s *set) contains(val int) bool {
	_, exists := s.data[val]
	return exists
}

func (s *set) size() int {
	return len(s.data)
}

func main() {
	fmt.Println("In hashset")

	myHashSet := GetHashSet()
	myHashSet.add(1)

	myHashSet.add(10)
	myHashSet.add(-20)
	myHashSet.add(30)
	myHashSet.add(40)
	myHashSet.add(-50)

	fmt.Println("\nCurrent Set is", myHashSet.data)

	myHashSet.add(30) // Duplicate
	myHashSet.add(60)
	myHashSet.add(70)
	myHashSet.add(80)

	myHashSet.remove(-50)

	fmt.Println("\nCurrent Set is", myHashSet.data)

	fmt.Println("\nSize of Set:", myHashSet.size())
	fmt.Println("Contains 40?", myHashSet.contains(40))
}
*/
