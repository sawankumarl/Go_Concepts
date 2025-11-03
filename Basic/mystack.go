package main

/*
import (
	"fmt"
)

type mystack struct {
	myslice []interface{}
}

func (st *mystack) push(val int) {
	st.myslice = append(st.myslice, val)
}

func (st *mystack) pop() {
	if len(st.myslice) == 0 {
		fmt.Println("No data to display")
	}

	sizeofStack := len(st.myslice)
	st.myslice = st.myslice[:sizeofStack-1]
}

func (st *mystack) display() {
	if len(st.myslice) == 0 {
		fmt.Println("No data to display")
	}
	fmt.Print("Current Data in the Stack is => ")
	sizeofStack := len(st.myslice)
	for i := sizeofStack - 1; i > 0; i-- {
		fmt.Print(st.myslice[i], " ")
	}
	fmt.Println(" ")
}

func main() {
	fmt.Print("my stack implement")
	stack := &mystack{}
	stack.push(10)

	stack.pop()

	stack.push(10)
	stack.push(20)
	stack.push(30)
	stack.push(40)

	stack.display()

	stack.pop()
	stack.pop()

	stack.display()

	stack.pop()

	stack.push(50)

	stack.display()
}
*/
